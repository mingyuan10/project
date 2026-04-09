package bootstrap

import (
	"fmt"

	"project/internal/config"
	"project/internal/router"
)

// Init 初始化所有资源
func Init(cfg *config.Config) (*router.Resources, error) {
	res := &router.Resources{}

	err := initLog(&cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("init_log_err:%v", err)
	}
	err = initDatabase(cfg, res)
	if err != nil {
		return nil, fmt.Errorf("init_database_err:%v", err)
	}
	err = initCache(cfg, res)
	if err != nil {
		return nil, fmt.Errorf("init_cache_err:%v", err)
	}

	initMetrics(cfg)

	return res, nil
}

// Close 关闭所有资源
func Close(cfg *config.Config) {
	closeDatabase(cfg)
	closeCache(cfg)
	syncLog()
}

// HealthCheck 检查所有资源健康状态
func HealthCheck(cfg *config.Config) map[string]string {
	status := make(map[string]string)

	healthCheckDatabase(cfg, status)
	healthCheckCache(cfg, status)

	return status
}
