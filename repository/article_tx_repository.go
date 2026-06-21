package repository

import (
	"context"
	"exchangeapp/models"

	"gorm.io/gorm"
)

type ArticleTxRepository struct {
	db *gorm.DB
}

func NewArticleTxRepository(db *gorm.DB) *ArticleTxRepository {
	return &ArticleTxRepository{db: db}
}

func (r *ArticleTxRepository) IncrementLikes(ctx context.Context, id uint, delta int64) error {
	return r.db.WithContext(ctx).
		Model(&models.Article{}).
		Where("id = ?", id).
		UpdateColumn("likes_count", gorm.Expr("likes_count + ?", delta)).
		Error
}
