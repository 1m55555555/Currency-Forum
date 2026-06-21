package service

import (
	"context"
	"errors"
	"exchangeapp/models"
	"exchangeapp/repository"
	"strings"

	"gorm.io/gorm"
)

type CreateArticleInput struct {//文章创建输入
	Title          string
	Content        string
	Preview        string
	BaseCurrency   string
	QuoteCurrency  string
	Status         string
	AuthorUsername string
}

type ArticleListInput struct {//文章列表输入
	Page          int
	Size          int
	Keyword       string
	BaseCurrency  string
	QuoteCurrency string
	Author        string
	Sort          string
}

type ArticleListResult struct {//文章列表结果
	Items      []models.Article      `json:"items"`
	Pagination repository.Pagination `json:"pagination"`
}

type ArticleService struct{}

func NewArticleService() *ArticleService {//创建文章服务实例
	return &ArticleService{}
}

func (s *ArticleService) Create(ctx context.Context, input CreateArticleInput) (*models.Article, error) {//创建文章
	author, err := userRepo().GetByUsername(ctx, input.AuthorUsername)//根据用户名获取作者信息
	if err != nil {
		return nil, err
	}

	article := &models.Article{
		Title:         strings.TrimSpace(input.Title),
		Content:       strings.TrimSpace(input.Content),
		Preview:       strings.TrimSpace(input.Preview),
		BaseCurrency:  strings.ToUpper(strings.TrimSpace(input.BaseCurrency)),
		QuoteCurrency: strings.ToUpper(strings.TrimSpace(input.QuoteCurrency)),
		Status:        normalizeArticleStatus(input.Status),
		AuthorID:      author.ID,
	}

	if err := articleRepo().Create(ctx, article); err != nil {
		return nil, err
	}

	return articleRepo().GetByID(ctx, article.ID)
}

func (s *ArticleService) List(ctx context.Context, input ArticleListInput) (*ArticleListResult, error) {
	items, total, err := articleRepo().List(ctx, repository.ArticleListFilter{
		Page:          input.Page,
		Size:          input.Size,
		Keyword:       strings.TrimSpace(input.Keyword),
		BaseCurrency:  input.BaseCurrency,
		QuoteCurrency: input.QuoteCurrency,
		Author:        strings.TrimSpace(input.Author),
		Sort:          input.Sort,
	})
	if err != nil {
		return nil, err
	}

	return &ArticleListResult{
		Items: items,
		Pagination: repository.Pagination{
			Page:  repository.NormalizePage(input.Page),
			Size:  repository.NormalizePageSize(input.Size),
			Total: total,
		},
	}, nil
}

func (s *ArticleService) GetByID(ctx context.Context, id uint) (*models.Article, error) {
	return articleRepo().GetByID(ctx, id)
}

func normalizeArticleStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "published":
		return "published"
	case "draft":
		return "draft"
	default:
		return "published"
	}
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
