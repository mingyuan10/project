package bootstrap

import (
	"log"

	"project/internal/config"
	"project/pkg/metrics"
)

// initMetrics 初始化 Prometheus 指标
func initMetrics(cfg *config.Config) {
	if cfg.Metrics.Enabled {
		log.Println("Initializing Prometheus metrics...")
		metrics.Init(cfg.Metrics.Namespace, cfg.Metrics.Subsystem)
		log.Println("Prometheus metrics initialized")
	}
}
