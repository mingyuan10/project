package bootstrap

import (
	"fmt"
	"log"

	"github.com/allegro/bigcache/v3"
	"github.com/redis/go-redis/v9"

	"project/internal/cache"
	"project/internal/config"
)

type CacheDependencies struct {
	Redis      *redis.Client
	LocalCache *bigcache.BigCache
}

func initCache(cfg *config.Config) (*CacheDependencies, error) {
	deps := &CacheDependencies{}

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
		client, err := cache.InitRedis(redisCfg)
		if err != nil {
			return nil, fmt.Errorf("Warning: Redis init failed: %v", err)
		}
		deps.Redis = client
		log.Println("Redis initialized")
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
		lc, err := cache.InitLocalCache(localCacheCfg)
		if err != nil {
			return nil, fmt.Errorf("Warning: Local cache init failed: %v", err)
		}
		deps.LocalCache = lc
		log.Println("Local cache initialized")
	}

	return deps, nil
}

func closeCache(deps *CacheDependencies) {
	if deps.Redis != nil {
		deps.Redis.Close()
	}
	if deps.LocalCache != nil {
		deps.LocalCache.Close()
	}
}
