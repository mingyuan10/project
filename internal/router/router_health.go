package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"project/internal/handler"
)

// registerHealthRoutes 注册健康检查相关路由
func registerHealthRoutes(app *fiber.App, pgDB, sqliteDB *gorm.DB) {
	h := handler.NewHealthHandler(pgDB, sqliteDB)

	app.Get("/", h.HandleRoot)
	// app.Get("/health", h.HandleHealth)
}
