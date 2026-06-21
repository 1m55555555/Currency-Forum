package config

import (
	"exchangeapp/config/global"
	"log"
)

func Close() {
	if global.RedisDB != nil {
		if err := global.RedisDB.Close(); err != nil {
			log.Printf("failed to close redis: %v", err)
		}
	}

	if global.Db != nil {
		sqlDB, err := global.Db.DB()
		if err != nil {
			log.Printf("failed to get sql db during shutdown: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}
}
// Close 关闭数据库连接和Redis连接，确保在程序退出时资源得到正确释放