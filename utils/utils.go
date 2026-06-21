package utils

import (
	"errors"
	"exchangeapp/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), 12)
	return string(hash), err
}

func GenerateJWT(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Duration(jwtExpireHours()) * time.Hour).Unix(),
	})
	signedToken, err := token.SignedString([]byte(jwtSecret()))
	return "Bearer " + signedToken, err
}

func CheckPassword(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func ParseJWT(tokenString string) (string, error) {
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret()), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return "", errors.New("username is not a string")
	}
	return username, nil
}

func jwtSecret() string {
	if config.AppConfig == nil || config.AppConfig.JWT.Secret == "" {
		return "dev-secret-change-me"
	}
	return config.AppConfig.JWT.Secret
}

func jwtExpireHours() int {
	if config.AppConfig == nil || config.AppConfig.JWT.ExpireHours <= 0 {
		return 72
	}
	return config.AppConfig.JWT.ExpireHours
}
