package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/controller"
	"project/internal/middleware"
	"project/internal/service"
)

type Dependencies struct {
	UserService *service.UserService
	ItemService *service.ItemService
}

func NewRouter(app *fiber.App, deps *Dependencies, cfg *config.Config) {
	app.Get("/", controller.HandleRoot)

	api := app.Group("/api")

	registerUserRoutes(api, deps.UserService)
	registerItemRoutes(api, deps.ItemService)

	if cfg.Metrics.Enabled {
		app.Use(middleware.PrometheusMiddleware())
		registerMetricsRoutes(app, cfg)
	}
}
