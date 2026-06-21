package repository

import (
	"context"
	"exchangeapp/models"

	"gorm.io/gorm"
)

type ArticleLikeRepository struct {
	db *gorm.DB
}

func NewArticleLikeRepository(db *gorm.DB) *ArticleLikeRepository {
	return &ArticleLikeRepository{db: db}
}

func (r *ArticleLikeRepository) Create(ctx context.Context, like *models.ArticleLike) error {
	return r.db.WithContext(ctx).Create(like).Error
}

func (r *ArticleLikeRepository) Exists(ctx context.Context, articleID, userID uint) (bool, error) {//检查用户是否已经点赞过该文章，如果查询失败就返回错误
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ArticleLike{}).
		Where("article_id = ? AND user_id = ?", articleID, userID).
		Count(&count).
		Error
	return count > 0, err
}

func (r *ArticleLikeRepository) CountByArticleID(ctx context.Context, articleID uint) (int64, error) {//根据文章ID获取点赞数量，如果查询失败就返回错误
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ArticleLike{}).
		Where("article_id = ?", articleID).
		Count(&count).
		Error
	return count, err
}
