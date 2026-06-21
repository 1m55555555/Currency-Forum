package controller

import (
	"exchangeapp/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createExchangeRateRequest struct {
	BaseCurrency  string  `json:"baseCurrency" binding:"required,len=3"`
	QuoteCurrency string  `json:"quoteCurrency" binding:"required,len=3"`
	Rate          float64 `json:"rate" binding:"required,gt=0"`
	Source        string  `json:"source"`
}

func CreateExchangeRate(ctx *gin.Context) {
	var req createExchangeRateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rate, err := service.NewExchangeRateService().Create(ctx, service.CreateExchangeRateInput{
		BaseCurrency:  req.BaseCurrency,
		QuoteCurrency: req.QuoteCurrency,
		Rate:          req.Rate,
		Source:        req.Source,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, rate)
}

func GetExchangeRates(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))
	latestOnly, _ := strconv.ParseBool(ctx.DefaultQuery("latestOnly", "false"))

	result, err := service.NewExchangeRateService().List(ctx, service.ExchangeRateListInput{
		Page:          page,
		Size:          size,
		BaseCurrency:  ctx.Query("baseCurrency"),
		QuoteCurrency: ctx.Query("quoteCurrency"),
		Source:        ctx.Query("source"),
		LatestOnly:    latestOnly,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
