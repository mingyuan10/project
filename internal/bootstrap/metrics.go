package bootstrap

import (
	"log"

	"project/internal/config"
	"project/internal/metrics"
)

func initMetrics(cfg *config.Config) {
	if cfg.Metrics.Enabled {
		log.Println("Initializing Prometheus metrics...")
		metrics.Init(cfg.Metrics.Namespace, cfg.Metrics.Subsystem)
		log.Println("Prometheus metrics initialized")
	}
}
