package service

import (
	"context"
	"errors"
	"exchangeapp/models"
	"exchangeapp/utils"

	"gorm.io/gorm"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Register(ctx context.Context, username, password string) (string, error) {
	repo := userRepo()
	if _, err := repo.GetByUsername(ctx, username); err == nil {
		return "", errors.New("username already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return "", err
	}

	user := &models.User{//创建用户对象，准备保存到数据库
		Username: username,
		Password: hashedPassword,
	}
	if err := repo.Create(ctx, user); err != nil {//保存用户到数据库，如果失败就返回错误
		return "", err
	}

	return utils.GenerateJWT(user.Username)
}

func (s *AuthService) Login(ctx context.Context, username, password string) (string, error) {
	user, err := userRepo().GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if !utils.CheckPassword(password, user.Password) {
		return "", ErrInvalidCredentials
	}

	return utils.GenerateJWT(user.Username)
}
