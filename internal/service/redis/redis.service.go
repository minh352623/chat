package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type (
	IRedisService interface {
		Get(ctx context.Context, key string) (string, error)
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Del(ctx context.Context, key string) error
		MGet(ctx context.Context, keys ...string) ([]string, error)
		MSet(ctx context.Context, keyValuePairs map[string]string) error
		WithDistributedLock(ctx context.Context, key string, ttlSeconds int64, fn func(ctx context.Context) error) error

		// Set operations
		SAdd(ctx context.Context, key string, members ...interface{}) error
		SRem(ctx context.Context, key string, members ...interface{}) error
		SMembers(ctx context.Context, key string) ([]string, error)
		SIsMember(ctx context.Context, key string, member interface{}) (bool, error)
		SCard(ctx context.Context, key string) (int64, error)

		// Hash operations
		HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error)
		HGet(ctx context.Context, key string, field string) (string, error)

		// Pipeline functionality
		Pipeline() redis.Pipeliner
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
