package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/controller"
	"project/internal/middleware"
	"project/internal/service"
)

func registerUserRoutes(v1 fiber.Router, userService *service.UserService) {
	h := controller.NewUserController(userService)

	users := v1.Group("/users", middleware.AuthMiddleware())
	users.Get("/", h.List)
	users.Get("/:id", h.Get)
	users.Post("/", h.Create)
	users.Put("/:id", h.Update)
	users.Delete("/:id", h.Delete)
}
