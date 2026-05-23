package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gofiber/fiber/v3"

	"project/internal/logger"
)

func Recover(l *logger.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx := c.Context()

		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				l.Panic(ctx, string(stack))
				c.Status(http.StatusInternalServerError)
			}
		}()
		return c.Next()
	}
}
