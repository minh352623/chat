package redis

import (
	"context"
	"time"
)

type (
	IRedisService interface {
		Get(ctx context.Context, key string) (string, error)
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Del(ctx context.Context, key string) error
		WithDistributedLock(ctx context.Context, key string, ttlSeconds int64, fn func(ctx context.Context) error) error
	}
)

var (
	localRedisService IRedisService
)

func RedisService() IRedisService {
	if localRedisService == nil {
		panic("RedisService not initialized")
	}
	return localRedisService
}

func InitRedisService(redisService IRedisService) {
	localRedisService = redisService
}
