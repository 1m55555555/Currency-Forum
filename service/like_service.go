package service

import (
	"context"
	"errors"
	"exchangeapp/config/global"
	"exchangeapp/models"
	"exchangeapp/repository"
	"fmt"
	"time"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

type LikeResult struct {//点赞结果
	AlreadyLiked bool  `json:"alreadyLiked"`//是否已经点赞过
	Likes        int64 `json:"likes"`       //当前点赞数
}


type LikeService struct{}

func NewLikeService() *LikeService {
	return &LikeService{}
}

func (s *LikeService) Like(ctx context.Context, articleID uint, username string) (*LikeResult, error) {
	article, err := articleRepo().GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}

	user, err := userRepo().GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	alreadyLiked := false
	err = global.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		likeRepo := repository.NewArticleLikeTxRepository(tx)
		txArticleRepo := repository.NewArticleTxRepository(tx)

		exists, err := likeRepo.Exists(ctx, article.ID, user.ID)
		if err != nil {
			return err
		}
		if exists {
			alreadyLiked = true
			return nil
		}

		if err := likeRepo.Create(ctx, &models.ArticleLike{
			ArticleID: article.ID,
			UserID:    user.ID,
		}); err != nil {
			return err
		}

		return txArticleRepo.IncrementLikes(ctx, article.ID, 1)
	})
	if err != nil {
		return nil, err
	}

	likes, err := articleLikeRepo().CountByArticleID(ctx, article.ID)
	if err != nil {
		return nil, err
	}

	if err := global.RedisDB.Set(likeCacheKey(article.ID), likes, 10*time.Minute).Err(); err != nil {
		return nil, err
	}

	return &LikeResult{
		AlreadyLiked: alreadyLiked,
		Likes:        likes,
	}, nil
}

func (s *LikeService) GetCount(ctx context.Context, articleID uint) (int64, error) {
	cacheKey := likeCacheKey(articleID)
	cached, err := global.RedisDB.Get(cacheKey).Int64()
	if err == nil {
		return cached, nil
	}
	if err != nil && err != redis.Nil {
		return 0, err
	}

	if _, err := articleRepo().GetByID(ctx, articleID); err != nil {
		return 0, err
	}

	likes, err := articleLikeRepo().CountByArticleID(ctx, articleID)
	if err != nil {
		return 0, err
	}

	if err := global.RedisDB.Set(cacheKey, likes, 10*time.Minute).Err(); err != nil {
		return 0, err
	}

	return likes, nil
}

func likeCacheKey(articleID uint) string {
	return fmt.Sprintf("article:%d:likes:count", articleID)
}

func IsInvalidCredentials(err error) bool {
	return errors.Is(err, ErrInvalidCredentials)
}
