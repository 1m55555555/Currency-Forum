package config

import (
	"exchangeapp/config/global"
	"exchangeapp/models"
	"log"
)

func migrateSchemas() {//自动迁移数据库表结构，如果失败就直接退出程序
	if err := global.Db.AutoMigrate(
		&models.User{},
		&models.Article{},
		&models.ArticleLike{},
	); err != nil {
		log.Fatalf("failed to migrate schemas: %v", err)
	}

	migrateExchangeRates()
}

func migrateExchangeRates() {
	if err := global.Db.AutoMigrate(&models.ExchangeRate{}); err != nil {
		log.Fatalf("failed to migrate exchange_rates schema: %v", err)
	}

	if global.Db.Migrator().HasColumn(&models.ExchangeRate{}, "from_currency") {//如果旧表中有from_currency列，就把它的值复制到新的base_currency列中
		if err := global.Db.Exec(`
			UPDATE exchange_rates
			SET base_currency = UPPER(TRIM(from_currency))
			WHERE (base_currency IS NULL OR base_currency = '')
			  AND from_currency IS NOT NULL
			  AND TRIM(from_currency) <> ''
		`).Error; err != nil {
			log.Fatalf("failed to backfill base_currency: %v", err)
		}
	}

	if global.Db.Migrator().HasColumn(&models.ExchangeRate{}, "to_currency") {//如果旧表中有to_currency列，就把它的值复制到新的quote_currency列中
		if err := global.Db.Exec(`
			UPDATE exchange_rates
			SET quote_currency = UPPER(TRIM(to_currency))
			WHERE (quote_currency IS NULL OR quote_currency = '')
			  AND to_currency IS NOT NULL
			  AND TRIM(to_currency) <> ''
		`).Error; err != nil {
			log.Fatalf("failed to backfill quote_currency: %v", err)
		}
	}

	if err := global.Db.Exec(`
		UPDATE exchange_rates
		SET captured_at = COALESCE(captured_at, date, created_at, updated_at, NOW(3))
		WHERE captured_at IS NULL
	`).Error; err != nil {
		log.Fatalf("failed to backfill captured_at: %v", err)
	}
}
