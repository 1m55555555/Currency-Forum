package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Port string
	}
	Database struct {
		Dsn          string
		MaxIdleConns int
		MaxOpenConns int
	}
	Redis struct {
		Addr     string
		Password string
		DB       int
	}
	JWT struct {
		Secret      string
		ExpireHours int
	}
	Query struct {
		DefaultPageSize int
		MaxPageSize     int
	}
}

var AppConfig *Config

func InitConfig() {
	viper.SetDefault("app.name", "CurrencyExchangeApp")
	viper.SetDefault("app.port", "3000")
	viper.SetDefault("redis.addr", "127.0.0.1:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("jwt.secret", "dev-secret-change-me")
	viper.SetDefault("jwt.expirehours", 72)
	viper.SetDefault("query.defaultpagesize", 10)
	viper.SetDefault("query.maxpagesize", 50)
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		log.Fatalf("unable to decode into struct: %v", err)
	}

	initDB()
	InitRedis()
	migrateSchemas()
}
