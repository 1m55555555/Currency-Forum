package service

import (
	"errors"
	"exchangeapp/config/global"
	"exchangeapp/repository"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

func userRepo() *repository.UserRepository {
	return repository.NewUserRepository(global.Db)
}

func articleRepo() *repository.ArticleRepository {
	return repository.NewArticleRepository(global.Db)
}

func articleLikeRepo() *repository.ArticleLikeRepository {
	return repository.NewArticleLikeRepository(global.Db)
}

func exchangeRateRepo() *repository.ExchangeRateRepository {
	return repository.NewExchangeRateRepository(global.Db)
}
