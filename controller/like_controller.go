package controller

import (
	"exchangeapp/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func LikeArticle(ctx *gin.Context) {
	articleID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}

	usernameRaw, ok := ctx.Get("username")
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	result, err := service.NewLikeService().Like(ctx, uint(articleID), usernameRaw.(string))
	if err != nil {
		if service.IsNotFound(err) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	message := "like success"
	if result.AlreadyLiked {
		message = "already liked"
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": message,
		"likes":   result.Likes,
	})
}

func GetArticleLike(ctx *gin.Context) {
	articleID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}

	likes, err := service.NewLikeService().GetCount(ctx, uint(articleID))
	if err != nil {
		if service.IsNotFound(err) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"likes": likes})
}
