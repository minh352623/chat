package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/service/post"
	redisService "ecom/internal/service/redis"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
)

type postCacheServiceImpl struct {
	redisService redisService.IRedisService
}

func NewPostCacheService(redisService redisService.IRedisService) post.IPostCacheService {
	return &postCacheServiceImpl{
		redisService: redisService,
	}
}

func (p *postCacheServiceImpl) GeneratePostCacheKey(postID string, operation string) string {
	return fmt.Sprintf("post:%s:%s", postID, operation)
}

func (p *postCacheServiceImpl) SerializePostData(data interface{}) (string, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("Failed to serialize post data", zap.Error(err))
		return "", fmt.Errorf("failed to serialize post data: %w", err)
	}
	return string(jsonBytes), nil
}

func (p *postCacheServiceImpl) DeserializePostData(data string, result interface{}) error {
	if err := json.Unmarshal([]byte(data), result); err != nil {
		global.Logger.Error("Failed to deserialize post data", zap.Error(err))
		return fmt.Errorf("failed to deserialize post data: %w", err)
	}
	return nil
}

func (p *postCacheServiceImpl) CachePost(ctx context.Context, postID string, data interface{}) error {
	cacheKey := p.GeneratePostCacheKey(postID, "data")
	serializedData, err := p.SerializePostData(data)
	if err != nil {
		return fmt.Errorf("failed to cache post: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, serializedData, 0); err != nil {
		global.Logger.Error("Failed to cache post", zap.String("postID", postID), zap.Error(err))
		return fmt.Errorf("failed to cache post: %w", err)
	}

	return nil
}

func (p *postCacheServiceImpl) GetCachedPost(ctx context.Context, postID string, result interface{}) error {
	cacheKey := p.GeneratePostCacheKey(postID, "data")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached post: %w", err)
	}

	if err := p.DeserializePostData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached post: %w", err)
	}

	global.Logger.Info("Successfully get cached post", zap.String("postID", postID))

	return nil
}

func (p *postCacheServiceImpl) InvalidatePostCache(ctx context.Context, postID string) error {
	cacheKey := p.GeneratePostCacheKey(postID, "data")
	if err := p.redisService.Del(ctx, cacheKey); err != nil {
		global.Logger.Error("Failed to invalidate post cache", zap.String("postID", postID), zap.Error(err))
		return fmt.Errorf("failed to invalidate post cache: %w", err)
	}

	return nil
}
