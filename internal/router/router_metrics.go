package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/middleware"
)

func registerMetricsRoutes(app *fiber.App, cfg *config.Config) {
	metrics := app.Group(cfg.Metrics.Path)
	metrics.Get("", middleware.PrometheusHandler())
}
