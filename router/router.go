package router

import (
	"exchangeapp/controller"
	"exchangeapp/controller/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middlewares.RequestID(), middlewares.AccessLogger())

	r.Static("/web", "./web")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/docs", "./docs/swagger.html")
	r.StaticFile("/openapi.yaml", "./docs/openapi.yaml")

	r.GET("/healthz", controller.HealthCheck)

	auth := r.Group("/api/auth")
	{
		auth.POST("/login", controller.Login)
		auth.POST("/register", controller.Register)
	}

	publicAPI := r.Group("/api")
	{
		publicAPI.GET("/exchangeRates", controller.GetExchangeRates)
		publicAPI.GET("/articles", controller.GetArticles)
		publicAPI.GET("/articles/:id", controller.GetArticleByID)
		publicAPI.GET("/articles/:id/like", controller.GetArticleLike)
	}

	protectedAPI := r.Group("/api")
	protectedAPI.Use(middlewares.AuthMiddleWare()) //这里加中间件是因为需要验证用户身份，只有登录用户才能访问这些接口
	{
		protectedAPI.POST("/exchangeRates", controller.CreateExchangeRate)
		protectedAPI.POST("/articles", controller.CreateArticle)
		protectedAPI.POST("/articles/:id/like", controller.LikeArticle)
	}

	return r
}
