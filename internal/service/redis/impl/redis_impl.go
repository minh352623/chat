package impl

import (
	"context"
	"ecom/global"
	redisService "ecom/internal/service/redis"
	"fmt"
	"time"

	"github.com/bsm/redislock"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type redisImpl struct {
	client *redis.Client
	locker *redislock.Client
}

func NewRedisServiceImpl(
	client *redis.Client,
) redisService.IRedisService {
	return &redisImpl{
		client: client,
		locker: redislock.New(client),
	}
}

func (r *redisImpl) Get(ctx context.Context, key string) (string, error) {
	return global.Rdb.Get(ctx, key).Result()
}

func (r *redisImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return global.Rdb.Set(ctx, key, value, expiration).Err()
}

func (r *redisImpl) Del(ctx context.Context, key string) error {
	return global.Rdb.Del(ctx, key).Err()
}

func (r *redisImpl) WithDistributedLock(ctx context.Context, key string, ttlSeconds int64, fn func(ctx context.Context) error) error {
	lockTTL := time.Duration(ttlSeconds) * time.Second
	var lock *redislock.Lock
	var err error
	for i := 0; i < 2; i++ {
		lock, err = r.locker.Obtain(ctx, key, lockTTL, nil)
		if err == redislock.ErrNotObtained {
			global.Logger.Info("WithDistributedLock", zap.String("key", key), zap.Int64("ttlSeconds", ttlSeconds), zap.Error(err))
			time.Sleep(100 * time.Millisecond) // Backoff before retry
			continue
		}
		if err != nil {
			global.Logger.Error("WithDistributedLock", zap.String("key", key), zap.Int64("ttlSeconds", ttlSeconds), zap.Error(err))
			return fmt.Errorf("error obtaining lock: %w", err)
		}
		break
	}

	defer func() {
		if lock != nil {
			lock.Release(ctx)
		}
	}()

	return fn(ctx)
}
