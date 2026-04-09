package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/middleware"
)

// registerMetricsRoutes 注册 Prometheus 指标路由
func RegisterMetricsRoutes(app *fiber.App, cfg *config.Config) {
	metrics := app.Group(cfg.Metrics.Path)
	metrics.Get("", middleware.PrometheusHandler())
}
