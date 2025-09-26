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
	return r.client.Get(ctx, key).Result()
}

func (r *redisImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *redisImpl) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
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

//define
// 1. SADD: Thêm phần tử vào set.
// 2. SREM: Xóa phần tử khỏi set.
// 3. SMEMBERS: Lấy tất cả phần tử trong set.
// 4. SISMEMBER: Kiểm tra phần tử có trong set không.
// 5. SCARD: Đếm số phần tử trong set.
// 6. SINTER: Lấy phần tử chung giữa các set. // tìm bạn chung trong facebook,
// 7. SDIFF: Lấy phần tử khác nhau giữa các set.
// 8.HINCRBY: Tăng giá trị của field trong hash.
// 9.HGET: Lấy giá trị của field trong hash.
// 10.Pipeline: Thực hiện nhiều lệnh Redis một lúc.

// implement
func (r *redisImpl) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SAdd(ctx, key, members...).Err()
}

func (r *redisImpl) SRem(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SRem(ctx, key, members...).Err()
}

func (r *redisImpl) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.client.SMembers(ctx, key).Result()
}

func (r *redisImpl) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return r.client.SIsMember(ctx, key, member).Result()
}

func (r *redisImpl) SCard(ctx context.Context, key string) (int64, error) {
	return r.client.SCard(ctx, key).Result()
}

func (r *redisImpl) HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error) {
	return r.client.HIncrBy(ctx, key, field, value).Result()
}

func (r *redisImpl) HGet(ctx context.Context, key string, field string) (string, error) {
	return r.client.HGet(ctx, key, field).Result()
}

func (r *redisImpl) Pipeline() redis.Pipeliner {
	pipe := r.client.Pipeline()
	return pipe
}
