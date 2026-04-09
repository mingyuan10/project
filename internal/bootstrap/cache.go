package bootstrap

import (
	"fmt"
	"log"

	"project/internal/config"
	"project/internal/router"
	"project/pkg/cache"
)

// initCache 初始化缓存
func initCache(cfg *config.Config, res *router.Resources) error {
	if cfg.Use.IsRedisEnabled() {
		log.Println("Initializing Redis...")

		redisCfg := cache.RedisCfg{
			Host:         cfg.Redis.Host,
			Port:         cfg.Redis.Port,
			Password:     cfg.Redis.Password,
			DB:           cfg.Redis.DB,
			DialTimeout:  cfg.Redis.DialTimeout,
			ReadTimeout:  cfg.Redis.ReadTimeout,
			WriteTimeout: cfg.Redis.WriteTimeout,
			PoolSize:     cfg.Redis.PoolSize,
		}
		err := cache.InitRedis(redisCfg)
		if err != nil {
			return fmt.Errorf("Warning: Redis init failed: %v", err)
		} else {
			res.Redis = cache.GetRedis()
			log.Println("Redis initialized")
		}
	}

	if cfg.Use.IsLocalCacheEnabled() {
		log.Println("Initializing local cache...")

		localCacheCfg := cache.LocalCacheConfig{
			CleanWindow:        cfg.LocalCache.CleanWindow,
			HardMaxCacheSize:   cfg.LocalCache.HardMaxCacheSize,
			LifeWindow:         cfg.LocalCache.LifeWindow,
			MaxEntriesInWindow: cfg.LocalCache.MaxEntriesInWindow,
			MaxEntrySize:       cfg.LocalCache.MaxEntrySize,
			Shards:             cfg.LocalCache.Shards,
		}
		err := cache.InitLocalCache(localCacheCfg)
		if err != nil {
			return fmt.Errorf("Warning: Local cache init failed: %v", err)
		} else {
			res.LocalCache = cache.GetLocalCache()
			log.Println("Local cache initialized")
		}
	}

	return nil
}

// closeCache 关闭缓存连接
func closeCache(cfg *config.Config) {
	if cfg.Use.IsRedisEnabled() {
		cache.CloseRedis()
	}
	if cfg.Use.IsLocalCacheEnabled() {
		cache.CloseLocalCache()
	}
}

// healthCheckCache 检查缓存健康状态
func healthCheckCache(cfg *config.Config, status map[string]string) {
	if cfg.Use.IsRedisEnabled() {
		if err := cache.HealthCheckRedis(); err != nil {
			status["redis"] = "disconnected: " + err.Error()
		} else {
			status["redis"] = "connected"
		}
	}

	if cfg.Use.IsLocalCacheEnabled() {
		if err := cache.HealthCheckLocalCache(); err != nil {
			status["local_cache"] = "disconnected: " + err.Error()
		} else {
			status["local_cache"] = "connected"
		}
	}
}
