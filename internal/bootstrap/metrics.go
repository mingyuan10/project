package bootstrap

import (
	"log"

	"project/internal/config"
	"project/internal/metrics"
)

func initMetrics(cfg *config.Config) *metrics.Metrics {
	if !cfg.Metrics.Enabled {
		return nil
	}

	log.Println("Initializing Prometheus metrics...")
	m := metrics.New(metrics.Config{
		Namespace: cfg.Metrics.Namespace,
		Subsystem: cfg.Metrics.Subsystem,
	})
	log.Println("Prometheus metrics initialized")
	return m
}
