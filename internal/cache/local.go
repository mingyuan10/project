package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/allegro/bigcache/v3"
)

type LocalCacheConfig struct {
	Shards             int  `json:"shards"`
	LifeWindow         int  `json:"life_window"`
	CleanWindow        int  `json:"clean_window"`
	MaxEntriesInWindow int  `json:"max_entries_in_window"`
	MaxEntrySize       int  `json:"max_entry_size"`
	HardMaxCacheSize   int  `json:"hard_max_cache_size"`
	Verbose            bool `json:"verbose"`
}

func InitLocalCache(cfg LocalCacheConfig) (*bigcache.BigCache, error) {
	cacheConfig := bigcache.DefaultConfig(time.Duration(cfg.LifeWindow) * time.Second)
	cacheConfig.Shards = cfg.Shards
	cacheConfig.CleanWindow = time.Duration(cfg.CleanWindow) * time.Second
	cacheConfig.MaxEntriesInWindow = cfg.MaxEntriesInWindow
	cacheConfig.MaxEntrySize = cfg.MaxEntrySize
	cacheConfig.HardMaxCacheSize = cfg.HardMaxCacheSize
	cacheConfig.Verbose = cfg.Verbose

	localCache, err := bigcache.New(context.Background(), cacheConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create local cache: %w", err)
	}

	log.Println("Local cache initialized successfully")
	return localCache, nil
}
