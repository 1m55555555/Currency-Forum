package models

import "gorm.io/gorm"

type ArticleLike struct {
	gorm.Model
	ArticleID uint `json:"articleId" gorm:"not null;uniqueIndex:idx_article_user_like"`
	UserID    uint `json:"userId" gorm:"not null;uniqueIndex:idx_article_user_like"`
}

func (ArticleLike) TableName() string {
	return "article_likes"
}
