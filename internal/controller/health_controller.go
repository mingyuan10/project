package controller

import (
	"github.com/gofiber/fiber/v3"

	"project/internal/response"
)

func HandleRoot(c fiber.Ctx) error {
	return response.Success(c, fiber.Map{
		"message": "Welcome to the API",
		"version": "1.0.0",
	})
}
