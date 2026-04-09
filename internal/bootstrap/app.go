package bootstrap

import (
	"project/internal/config"
	"project/internal/middleware"
	"project/internal/router"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
)

func NewApp(cfg *config.Config) *fiber.App {

	app := fiber.New(fiber.Config{
		AppName:          "API Server",
		JSONEncoder:      sonic.Marshal,
		JSONDecoder:      sonic.Unmarshal,
		ReadTimeout:      time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout:     time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:      time.Duration(cfg.Server.IdleTimeout) * time.Second,
		Immutable:        true,
		DisableKeepalive: false,
	})

	// 全局中间件
	app.Use(middleware.CORSMiddleware())
	app.Use(middleware.RequestID())
	app.Use(middleware.Recover())

	// Prometheus 中间件（如果启用）
	if cfg.Metrics.Enabled {
		app.Use(middleware.PrometheusMiddleware())
		router.RegisterMetricsRoutes(app, cfg)
	}

	return app
}
