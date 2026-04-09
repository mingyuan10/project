package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"project/internal/handler"
	"project/internal/middleware"
)

// registerUserRoutes 注册用户相关路由
func registerUserRoutes(v1 fiber.Router, pgDB *gorm.DB) {
	h := handler.NewUserHandler(pgDB)

	// 需要认证的路由
	users := v1.Group("/users", middleware.AuthMiddleware())
	users.Get("/", h.HandleListUsers)
	users.Get("/:id", h.HandleGetUser)
	users.Post("/", h.HandleCreateUser)
	users.Put("/:id", h.HandleUpdateUser)
	users.Delete("/:id", h.HandleDeleteUser)
}
