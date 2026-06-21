package controller

import (
	"exchangeapp/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createArticleRequest struct {
	Title         string `json:"title" binding:"required,min=3,max=120"`
	Content       string `json:"content" binding:"required,min=10"`
	Preview       string `json:"preview" binding:"required,min=5,max=255"`
	BaseCurrency  string `json:"baseCurrency" binding:"required,len=3"`
	QuoteCurrency string `json:"quoteCurrency" binding:"required,len=3"`
	Status        string `json:"status"`
}

func CreateArticle(ctx *gin.Context) {
	var req createArticleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := ctx.Get("username")
	article, err := service.NewArticleService().Create(ctx, service.CreateArticleInput{
		Title:          req.Title,
		Content:        req.Content,
		Preview:        req.Preview,
		BaseCurrency:   req.BaseCurrency,
		QuoteCurrency:  req.QuoteCurrency,
		Status:         req.Status,
		AuthorUsername: username.(string),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, article)
}

func GetArticles(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))

	result, err := service.NewArticleService().List(ctx, service.ArticleListInput{
		Page:          page,
		Size:          size,
		Keyword:       ctx.Query("keyword"),
		BaseCurrency:  ctx.Query("baseCurrency"),
		QuoteCurrency: ctx.Query("quoteCurrency"),
		Author:        ctx.Query("author"),
		Sort:          ctx.DefaultQuery("sort", "newest"),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func GetArticleByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)//这里的id是从URL路径中获取的，应该是一个数字，如果解析失败就返回错误
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}

	article, err := service.NewArticleService().GetByID(ctx, uint(id))
	if err != nil {
		if service.IsNotFound(err) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, article)
}
