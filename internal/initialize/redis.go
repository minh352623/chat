package initialize

import (
	"context"
	"ecom/global"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var ctx = context.Background()

func initRedis() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", global.Config.Redis.Host, global.Config.Redis.Port),
		Password: global.Config.Redis.Password,
		DB:       global.Config.Redis.DB,
		PoolSize: global.Config.Redis.PoolSize,
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		global.Logger.Error("Redis connect error", zap.Error(err))
	}

	fmt.Println("Redis connect success")

	global.Rdb = rdb
}

func InitRedisSentinel() {
	r := global.Config.Redis

	rdb := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:     r.SentinelMasterName, // Tên master do Sentinel quản lý
		SentinelAddrs:  []string{r.Sentinel1, r.Sentinel2, r.Sentinel3},
		DB:             r.SentinelDB,       // Sử dụng database mặc định
		Password:       r.SentinelPassword, // Nếu Redis có mật khẩu, điền vào đây
		PoolSize:       r.PoolSize,
		MaxActiveConns: 3000,
	})

	// Check the connection
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis Sentinel: %v", err)
	}

	fmt.Println("Connected to Redis Sentinel successfully!")

	// Try setting and getting a value
	err = rdb.Set(ctx, "test_key", "Hello Redis Sentinel!", 0).Err()
	if err != nil {
		log.Fatalf("Error setting key: %v", err)
	}

	val, err := rdb.Get(ctx, "test_key").Result()
	if err != nil {
		log.Fatalf("Error getting key: %v", err)
	}

	fmt.Println("Value of test_key:", val)

	global.Logger.Info("Initializing RedisSentinel Successfully")
	global.Rdb = rdb
	// redisExample()
}
