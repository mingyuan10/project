package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/metrics"
	"project/internal/middleware"
)

func registerMetricsRoutes(app *fiber.App, cfg *config.Config, m *metrics.Metrics) {
	path := app.Group(cfg.Metrics.Path)
	path.Get("", middleware.PrometheusHandler(m))
}
