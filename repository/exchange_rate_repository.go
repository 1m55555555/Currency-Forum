package repository

import (
	"context"
	"exchangeapp/models"
	"strings"

	"gorm.io/gorm"
)

type ExchangeRateListFilter struct {
	Page          int
	Size          int
	BaseCurrency  string
	QuoteCurrency string
	Source        string
	LatestOnly    bool
}

type ExchangeRateRepository struct {
	db *gorm.DB
}

func NewExchangeRateRepository(db *gorm.DB) *ExchangeRateRepository {
	return &ExchangeRateRepository{db: db}
}

func (r *ExchangeRateRepository) Create(ctx context.Context, rate *models.ExchangeRate) error {
	return r.db.WithContext(ctx).Create(rate).Error
}

func (r *ExchangeRateRepository) List(ctx context.Context, filter ExchangeRateListFilter) ([]models.ExchangeRate, int64, error) {
	var (
		rates []models.ExchangeRate
		total int64
	)

	page := NormalizePage(filter.Page)
	size := NormalizePageSize(filter.Size)

	query := r.db.WithContext(ctx).Model(&models.ExchangeRate{})
	if filter.BaseCurrency != "" {
		query = query.Where("base_currency = ?", strings.ToUpper(filter.BaseCurrency))
	}
	if filter.QuoteCurrency != "" {
		query = query.Where("quote_currency = ?", strings.ToUpper(filter.QuoteCurrency))
	}
	if filter.Source != "" {
		query = query.Where("source = ?", filter.Source)
	}
	if filter.LatestOnly {
		subQuery := r.db.WithContext(ctx).
			Model(&models.ExchangeRate{}).
			Select("MAX(id)").
			Group("base_currency, quote_currency")
		query = query.Where("id IN (?)", subQuery)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("captured_at DESC").Offset((page - 1) * size).Limit(size).Find(&rates).Error
	return rates, total, err
}
