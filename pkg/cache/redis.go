package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

type RedisCfg struct {
	Host         string
	Port         int
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  int
	ReadTimeout  int
	WriteTimeout int
	PoolTimeout  int
}

// InitRedis 初始化 Redis 连接
func InitRedis(cfg RedisCfg) error {

	// 创建 Redis 客户端
	redisClient = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  time.Duration(cfg.DialTimeout) * time.Second,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		PoolTimeout:  time.Duration(cfg.PoolTimeout) * time.Second,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to ping redis: %w", err)
	}

	log.Println("Redis connection established successfully")
	return nil
}

// GetRedis 获取 Redis 客户端
func GetRedis() *redis.Client {
	return redisClient
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() {
	if redisClient != nil {
		if err := redisClient.Close(); err != nil {
			log.Printf("Failed to close Redis connection: %v", err)
		} else {
			log.Println("Redis connection closed")
		}
	}
}

// HealthCheckRedis 检查 Redis 健康状态
func HealthCheckRedis() error {
	if redisClient == nil {
		return fmt.Errorf("redis is not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return redisClient.Ping(ctx).Err()
}

// RedisSet 设置缓存
func RedisSet(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	if redisClient == nil {
		return fmt.Errorf("redis is not initialized")
	}
	return redisClient.Set(ctx, key, value, expiration).Err()
}

// RedisGet 获取缓存
func RedisGet(ctx context.Context, key string) (string, error) {
	if redisClient == nil {
		return "", fmt.Errorf("redis is not initialized")
	}
	return redisClient.Get(ctx, key).Result()
}

// RedisDelete 删除缓存
func RedisDelete(ctx context.Context, keys ...string) error {
	if redisClient == nil {
		return fmt.Errorf("redis is not initialized")
	}
	return redisClient.Del(ctx, keys...).Err()
}

// RedisExists 检查键是否存在
func RedisExists(ctx context.Context, keys ...string) (int64, error) {
	if redisClient == nil {
		return 0, fmt.Errorf("redis is not initialized")
	}
	return redisClient.Exists(ctx, keys...).Result()
}
