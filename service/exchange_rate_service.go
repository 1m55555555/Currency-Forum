package service

import (
	"context"
	"exchangeapp/models"
	"exchangeapp/repository"
	"strings"
	"time"
)

type CreateExchangeRateInput struct {//创建汇率输入
	BaseCurrency  string
	QuoteCurrency string
	Rate          float64
	Source        string
}

type ExchangeRateListInput struct {//汇率列表输入
	Page          int
	Size          int
	BaseCurrency  string
	QuoteCurrency string
	Source        string
	LatestOnly    bool
}

type ExchangeRateListResult struct {//汇率列表结果
	Items      []models.ExchangeRate `json:"items"`
	Pagination repository.Pagination `json:"pagination"`
}

type ExchangeRateService struct{}

func NewExchangeRateService() *ExchangeRateService {
	return &ExchangeRateService{}
}

func (s *ExchangeRateService) Create(ctx context.Context, input CreateExchangeRateInput) (*models.ExchangeRate, error) {
	rate := &models.ExchangeRate{
		BaseCurrency:  strings.ToUpper(strings.TrimSpace(input.BaseCurrency)),
		QuoteCurrency: strings.ToUpper(strings.TrimSpace(input.QuoteCurrency)),
		Rate:          input.Rate,
		Source:        normalizeSource(input.Source),
		CapturedAt:    time.Now(),
	}
	if err := exchangeRateRepo().Create(ctx, rate); err != nil {
		return nil, err
	}
	return rate, nil
}

func (s *ExchangeRateService) List(ctx context.Context, input ExchangeRateListInput) (*ExchangeRateListResult, error) {
	items, total, err := exchangeRateRepo().List(ctx, repository.ExchangeRateListFilter{
		Page:          input.Page,
		Size:          input.Size,
		BaseCurrency:  input.BaseCurrency,
		QuoteCurrency: input.QuoteCurrency,
		Source:        strings.TrimSpace(input.Source),
		LatestOnly:    input.LatestOnly,
	})
	if err != nil {
		return nil, err
	}

	return &ExchangeRateListResult{
		Items: items,
		Pagination: repository.Pagination{
			Page:  repository.NormalizePage(input.Page),
			Size:  repository.NormalizePageSize(input.Size),
			Total: total,
		},
	}, nil
}

func normalizeSource(source string) string {
	if strings.TrimSpace(source) == "" {
		return "manual"
	}
	return strings.ToLower(strings.TrimSpace(source))
}
