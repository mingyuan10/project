package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/allegro/bigcache/v3"
)

var localCache *bigcache.BigCache

type LocalCacheConfig struct {
	Shards             int  `json:"shards"`
	LifeWindow         int  `json:"life_window"`
	CleanWindow        int  `json:"clean_window"`
	MaxEntriesInWindow int  `json:"max_entries_in_window"`
	MaxEntrySize       int  `json:"max_entry_size"`
	HardMaxCacheSize   int  `json:"hard_max_cache_size"`
	Verbose            bool `json:"verbose"`
}

// InitLocalCache 初始化本地缓存
func InitLocalCache(cfg LocalCacheConfig) error {

	// 配置 bigcache
	cacheConfig := bigcache.DefaultConfig(time.Duration(cfg.LifeWindow) * time.Second)
	cacheConfig.Shards = cfg.Shards
	cacheConfig.CleanWindow = time.Duration(cfg.CleanWindow) * time.Second
	cacheConfig.MaxEntriesInWindow = cfg.MaxEntriesInWindow
	cacheConfig.MaxEntrySize = cfg.MaxEntrySize
	cacheConfig.HardMaxCacheSize = cfg.HardMaxCacheSize
	cacheConfig.Verbose = cfg.Verbose

	// 创建缓存实例
	var err error
	localCache, err = bigcache.New(context.Background(), cacheConfig)
	if err != nil {
		return fmt.Errorf("failed to create local cache: %w", err)
	}

	log.Println("Local cache initialized successfully")
	return nil
}

// GetLocalCache 获取本地缓存实例
func GetLocalCache() *bigcache.BigCache {
	return localCache
}

// CloseLocalCache 关闭本地缓存
func CloseLocalCache() {
	if localCache != nil {
		if err := localCache.Close(); err != nil {
			log.Printf("Failed to close local cache: %v", err)
		} else {
			log.Println("Local cache closed")
		}
	}
}

// HealthCheckLocalCache 检查本地缓存健康状态
func HealthCheckLocalCache() error {
	if localCache == nil {
		return fmt.Errorf("local cache is not initialized")
	}
	return nil
}

// LocalCacheSet 设置缓存
func LocalCacheSet(key string, value []byte) error {
	if localCache == nil {
		return fmt.Errorf("local cache is not initialized")
	}
	return localCache.Set(key, value)
}

// LocalCacheGet 获取缓存
func LocalCacheGet(key string) ([]byte, error) {
	if localCache == nil {
		return nil, fmt.Errorf("local cache is not initialized")
	}
	return localCache.Get(key)
}

// LocalCacheDelete 删除缓存
func LocalCacheDelete(key string) error {
	if localCache == nil {
		return fmt.Errorf("local cache is not initialized")
	}
	return localCache.Delete(key)
}

// LocalCacheReset 重置缓存
func LocalCacheReset() error {
	if localCache == nil {
		return fmt.Errorf("local cache is not initialized")
	}
	return localCache.Reset()
}

// LocalCacheLen 获取缓存条目数量
func LocalCacheLen() int {
	if localCache == nil {
		return 0
	}
	return localCache.Len()
}

// LocalCacheCapacity 获取缓存容量
func LocalCacheCapacity() int {
	if localCache == nil {
		return 0
	}
	return localCache.Capacity()
}
