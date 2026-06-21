package models

import (
	"time"

	"gorm.io/gorm"
)

type ExchangeRate struct {
	gorm.Model
	BaseCurrency  string    `json:"baseCurrency" gorm:"size:16;not null;index:idx_rate_pair"`
	QuoteCurrency string    `json:"quoteCurrency" gorm:"size:16;not null;index:idx_rate_pair"`
	Rate          float64   `json:"rate" gorm:"type:decimal(18,6);not null"`
	Source        string    `json:"source" gorm:"size:64;not null;default:'manual';index"`
	CapturedAt    time.Time `json:"capturedAt" gorm:"index:idx_rate_pair"`//汇率数据的捕获时间，用于记录汇率数据的时间戳，方便后续分析和展示
}

func (ExchangeRate) TableName() string {
	return "exchange_rates"
}
