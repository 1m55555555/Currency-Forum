package models

import "gorm.io/gorm"

type Article struct {
	gorm.Model
	Title         string `json:"title" gorm:"size:120;not null;index"`
	Content       string `json:"content" gorm:"type:text;not null"`//内容
	Preview       string `json:"preview" gorm:"size:255;not null"`//摘要
	BaseCurrency  string `json:"baseCurrency" gorm:"size:16;not null;index:idx_article_pair"`//基础货币
	QuoteCurrency string `json:"quoteCurrency" gorm:"size:16;not null;index:idx_article_pair"`//报价货币
	Status        string `json:"status" gorm:"size:32;not null;default:'published';index"`//状态：published、draft、archived
	LikesCount    int64  `json:"likesCount" gorm:"not null;default:0;index"`//点赞数
	AuthorID      uint   `json:"authorId" gorm:"not null;index"`//作者ID
	Author        User   `json:"author" gorm:"foreignKey:AuthorID"`//关联用户表，获取作者信息
}

func (Article) TableName() string {
	return "articles"
}
