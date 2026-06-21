package middlewares

import (
	"exchangeapp/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleWare() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := ctx.GetHeader("Authorization")
		if token == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			ctx.Abort()
			return
		}

		username, err := utils.ParseJWT(token)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			ctx.Abort()
			return
		}

		ctx.Set("username", username)
		ctx.Next()
	}
}
//我在项目里把 JWT 校验放到了 Gin 中间件里。中间件会先从请求头读取 Authorization，如果没有 token 或 token 非法，
//就直接返回 401 并中断请求；如果校验通过，就把解析出的用户名放进上下文，
//后续像发帖、点赞这类接口可以直接从上下文拿当前用户信息。这样做的好处是把鉴权逻辑统一收口，避免每个接口重复写一遍 token 解析代码。