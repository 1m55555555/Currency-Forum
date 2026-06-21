package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string    `json:"username" gorm:"size:64;not null;uniqueIndex"`
	Password string    `json:"-" gorm:"size:255;not null"`
	Articles []Article `json:"-" gorm:"foreignKey:AuthorID"`//关联文章表，获取用户的文章列表
}
