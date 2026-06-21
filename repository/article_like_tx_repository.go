package repository

import (
	"context"
	"exchangeapp/models"

	"gorm.io/gorm"
)

type ArticleLikeTxRepository struct {
	db *gorm.DB
}

func NewArticleLikeTxRepository(db *gorm.DB) *ArticleLikeTxRepository {
	return &ArticleLikeTxRepository{db: db}
}

func (r *ArticleLikeTxRepository) Create(ctx context.Context, like *models.ArticleLike) error {
	return r.db.WithContext(ctx).Create(like).Error
}

func (r *ArticleLikeTxRepository) Exists(ctx context.Context, articleID, userID uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ArticleLike{}).
		Where("article_id = ? AND user_id = ?", articleID, userID).
		Count(&count).
		Error
	return count > 0, err
}
