package controller

import (
	"exchangeapp/config/global"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthCheck(ctx *gin.Context) {
	dbStatus := "up"
	redisStatus := "up"

	sqlDB, err := global.Db.DB()
	if err != nil || sqlDB.Ping() != nil {
		dbStatus = "down"
	}
	if _, err := global.RedisDB.Ping().Result(); err != nil {
		redisStatus = "down"
	}

	statusCode := http.StatusOK
	status := "ok"
	if dbStatus != "up" || redisStatus != "up" {
		statusCode = http.StatusServiceUnavailable
		status = "degraded"
	}

	ctx.JSON(statusCode, gin.H{
		"status": status,
		"db":     dbStatus,
		"redis":  redisStatus,
	})
}
