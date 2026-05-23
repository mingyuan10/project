package bootstrap

import (
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"

	"project/internal/config"
	"project/internal/logger"
	"project/internal/middleware"
)

func NewApp(cfg *config.Config, l *logger.Logger) *fiber.App {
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

	app.Use(middleware.CORSMiddleware())
	app.Use(middleware.RequestID())
	app.Use(middleware.Recover(l))

	return app
}
