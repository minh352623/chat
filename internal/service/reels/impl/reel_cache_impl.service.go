package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	redisService "ecom/internal/service/redis"
	"ecom/internal/service/reels"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
)

type reelCacheServiceImpl struct {
	redisService redisService.IRedisService
}

func NewReelCacheService(redisService redisService.IRedisService) reels.IReelCacheService {
	return &reelCacheServiceImpl{
		redisService: redisService,
	}
}

func (p *reelCacheServiceImpl) GetTotalLikes(ctx context.Context, result *int64) error {
	cacheKey := p.GenerateCacheKey("", "total_likes")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached total_likes reel: %w", err)
	}

	if err := p.DeserializeData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached total_likes reel: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) GetTotalReels(ctx context.Context, result *int64) error {
	cacheKey := p.GenerateCacheKey("", "total_reels")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached total_reels reel: %w", err)
	}

	if err := p.DeserializeData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached total_reels reel: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) GetTotalComments(ctx context.Context, result *int64) error {
	cacheKey := p.GenerateCacheKey("", "total_comments")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached total_comments reel: %w", err)
	}

	if err := p.DeserializeData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached total_reels reel: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) GetTotalCommentsForReel(ctx context.Context, reelID string, total int64) error {
	cacheKey := p.GenerateCacheKey(reelID, "total_comments")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached total_comments reel: %w", err)
	}

	if err := p.DeserializeData(cachedData, total); err != nil {
		return fmt.Errorf("failed to deserialize cached total_comments reel: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) CacheTotalReels(ctx context.Context, total int64) error {
	cacheKey := p.GenerateCacheKey("", "total_reels")
	serializedData, err := json.Marshal(total)
	if err != nil {
		global.Logger.Error("Failed to serialize total_comreel reel", zap.Error(err))
		return fmt.Errorf("failed to serialize total_comreel reel: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, string(serializedData), 0); err != nil {
		global.Logger.Error("Failed to cache total_comreel reel", zap.String("reelID", ""), zap.Error(err))
		return fmt.Errorf("failed to cache total_comreel reel: %w", err)
	}

	return nil
}

func (p *reelCacheServiceImpl) CacheTotalLikes(ctx context.Context, total int64) error {
	cacheKey := p.GenerateCacheKey("", "total_likes")
	serializedData, err := json.Marshal(total)
	if err != nil {
		global.Logger.Error("Failed to serialize total_comments reel", zap.Error(err))
		return fmt.Errorf("failed to serialize total_comments reel: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, string(serializedData), 0); err != nil {
		global.Logger.Error("Failed to cache total_comments reel", zap.String("reelID", ""), zap.Error(err))
		return fmt.Errorf("failed to cache total_comments reel: %w", err)
	}

	return nil
}

func (p *reelCacheServiceImpl) CacheTotalComments(ctx context.Context, reelID string, total int64) error {
	cacheKey := p.GenerateCacheKey(reelID, "total_comments")
	serializedData, err := json.Marshal(total)
	if err != nil {
		global.Logger.Error("Failed to serialize total_comments reel", zap.Error(err))
		return fmt.Errorf("failed to serialize total_comments reel: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, string(serializedData), 0); err != nil {
		global.Logger.Error("Failed to cache total_comments reel", zap.String("reelID", reelID), zap.Error(err))
		return fmt.Errorf("failed to cache total_comments reel: %w", err)
	}

	return nil
}

func (p *reelCacheServiceImpl) CachedIsLiked(ctx context.Context, reelID string, isLiked bool, userID string) error {
	cacheKey := p.GenerateCacheKey(reelID, fmt.Sprintf("is_liked:%s", userID))
	serializedData, err := json.Marshal(map[string]bool{"is_liked": isLiked})
	if err != nil {
		global.Logger.Error("Failed to serialize is_liked reel", zap.Error(err))
		return fmt.Errorf("failed to serialize is_liked reel: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, string(serializedData), 0); err != nil {
		global.Logger.Error("Failed to cache is_liked reel", zap.String("reelID", ""), zap.Error(err))
		return fmt.Errorf("failed to cache is_liked reel: %w", err)
	}

	return nil
}

func (p *reelCacheServiceImpl) GetCachedIsLiked(ctx context.Context, reelID string, userId string, result *map[string]interface{}) error {
	cacheKey := p.GenerateCacheKey(reelID, fmt.Sprintf("is_liked:%s", userId))
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached is_liked reel: %w", err)
	}

	if err := p.DeserializeData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached is_liked reel: %w", err)
	}

	return nil
}

func (p *reelCacheServiceImpl) GenerateCacheKey(reelID string, operation string) string {
	return fmt.Sprintf("reels:%s:%s", reelID, operation)
}

func (p *reelCacheServiceImpl) SerializePostData(data interface{}) (string, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("Failed to serialize reels data", zap.Error(err))
		return "", fmt.Errorf("failed to serialize reels data: %w", err)
	}
	return string(jsonBytes), nil
}

func (p *reelCacheServiceImpl) DeserializeData(data string, result interface{}) error {
	if err := json.Unmarshal([]byte(data), result); err != nil {
		global.Logger.Error("Failed to deserialize reels data", zap.Error(err))
		return fmt.Errorf("failed to deserialize reels data: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) GetCachedReelResponse(ctx context.Context, reelID string, result *model.ReelResponse) error {
	cacheKey := p.GenerateCacheKey(reelID, "reel_response")
	cachedData, err := p.redisService.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("failed to get cached reel response: %w", err)
	}

	if err := p.DeserializeData(cachedData, result); err != nil {
		return fmt.Errorf("failed to deserialize cached reel response: %w", err)
	}
	return nil
}

func (p *reelCacheServiceImpl) CacheReelResponse(ctx context.Context, reelID string, response *model.ReelResponse) error {
	cacheKey := p.GenerateCacheKey(reelID, "reel_response")
	serializedData, err := json.Marshal(response)
	if err != nil {
		global.Logger.Error("Failed to serialize reel response", zap.Error(err))
		return fmt.Errorf("failed to serialize reel response: %w", err)
	}

	if err := p.redisService.Set(ctx, cacheKey, string(serializedData), 10*time.Second); err != nil {
		global.Logger.Error("Failed to cache reel response", zap.String("reelID", reelID), zap.Error(err))
		return fmt.Errorf("failed to cache reel response: %w", err)
	}

	return nil
}
