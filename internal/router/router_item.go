package router

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/controller"
	"project/internal/middleware"
	"project/internal/service"
)

func registerItemRoutes(v1 fiber.Router, itemService *service.ItemService) {
	h := controller.NewItemController(itemService)

	items := v1.Group("/items", middleware.AuthMiddleware())
	items.Get("/", h.List)
	items.Get("/:id", h.Get)
	items.Post("/", h.Create)
	items.Put("/:id", h.Update)
	items.Delete("/:id", h.Delete)
}
