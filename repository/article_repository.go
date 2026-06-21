package repository

import (
	"context"
	"exchangeapp/models"
	"strings"

	"gorm.io/gorm"
)

type ArticleListFilter struct {//文章列表过滤条件
	Page          int
	Size          int
	Keyword       string
	BaseCurrency  string
	QuoteCurrency string
	Author        string
	Sort          string
}

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(ctx context.Context, article *models.Article) error {
	return r.db.WithContext(ctx).Create(article).Error
}

func (r *ArticleRepository) GetByID(ctx context.Context, id uint) (*models.Article, error) {
	var article models.Article
	if err := r.db.WithContext(ctx).Preload("Author").First(&article, id).Error; err != nil {//根据ID获取文章，如果失败就返回错误
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepository) List(ctx context.Context, filter ArticleListFilter) ([]models.Article, int64, error) {//根据过滤条件获取文章列表和总数，如果失败就返回错误
	var (
		articles []models.Article
		total    int64
	)

	page := NormalizePage(filter.Page)
	size := NormalizePageSize(filter.Size)

	query := r.db.WithContext(ctx).Model(&models.Article{}).Preload("Author")//query是一个gorm查询对象，初始时是针对Article模型的，并且预加载了Author关联，以便在获取文章时同时获取作者信息
	if filter.Keyword != "" {
		keyword := "%" + strings.TrimSpace(filter.Keyword) + "%"
		query = query.Where("title LIKE ? OR preview LIKE ? OR content LIKE ?", keyword, keyword, keyword)//如果关键词不为空，就在标题、预览和内容中搜索包含关键词的文章
	}
	if filter.BaseCurrency != "" {
		query = query.Where("base_currency = ?", strings.ToUpper(filter.BaseCurrency))//如果基础货币不为空，就过滤出基础货币匹配的文章
	}
	if filter.QuoteCurrency != "" {
		query = query.Where("quote_currency = ?", strings.ToUpper(filter.QuoteCurrency))//如果报价货币不为空，就过滤出报价货币匹配的文章
	}
	if filter.Author != "" {
		query = query.Joins("JOIN users ON users.id = articles.author_id").Where("users.username = ?", filter.Author)//如果作者不为空，就通过连接用户表来过滤出作者匹配的文章
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch filter.Sort {
	case "popular":
		query = query.Order("likes_count DESC").Order("created_at DESC")
	case "oldest":
		query = query.Order("created_at ASC")
	default:
		query = query.Order("created_at DESC")
	}

	err := query.Offset((page - 1) * size).Limit(size).Find(&articles).Error
	return articles, total, err
}

func (r *ArticleRepository) IncrementLikes(ctx context.Context, id uint, delta int64) error {//增加文章的点赞数量，如果失败就返回错误
	return r.db.WithContext(ctx).
		Model(&models.Article{}).
		Where("id = ?", id).
		UpdateColumn("likes_count", gorm.Expr("likes_count + ?", delta)).
		Error
}

func (r *ArticleRepository) CountLikesFromDB(ctx context.Context, id uint) (int64, error) {//从数据库中获取文章的点赞数量，如果失败就返回错误
	var article models.Article
	if err := r.db.WithContext(ctx).Select("likes_count").First(&article, id).Error; err != nil {
		return 0, err
	}
	return article.LikesCount, nil
}
