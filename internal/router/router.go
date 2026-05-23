package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/controller"
	"project/internal/metrics"
	"project/internal/middleware"
	"project/internal/service"
)

type Dependencies struct {
	UserService *service.UserService
	ItemService *service.ItemService
	Metrics     *metrics.Metrics
}

func NewRouter(app *fiber.App, deps *Dependencies, cfg *config.Config) {
	app.Get("/", controller.HandleRoot)

	api := app.Group("/api")

	registerUserRoutes(api, deps.UserService)
	registerItemRoutes(api, deps.ItemService)

	if cfg.Metrics.Enabled && deps.Metrics != nil {
		app.Use(middleware.PrometheusMiddleware(deps.Metrics))
		registerMetricsRoutes(app, cfg, deps.Metrics)
	}
}
