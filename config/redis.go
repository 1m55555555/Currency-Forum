package config

import (
	"exchangeapp/config/global"
	"log"

	"github.com/go-redis/redis"
)

func InitRedis() {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     AppConfig.Redis.Addr,
		DB:       AppConfig.Redis.DB,
		Password: AppConfig.Redis.Password,
	})

	if _, err := redisClient.Ping().Result(); err != nil {//这里的ping是为了测试连接是否成功，如果失败就直接退出程序
		log.Fatalf("failed to configure redis, got error: %v", err)
	}

	global.RedisDB = redisClient
}
