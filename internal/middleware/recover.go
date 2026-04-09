package middleware

import (
	"net/http"
	"runtime/debug"

	"project/pkg/zap"
	"project/tools"

	"github.com/gofiber/fiber/v3"
)

func Recover() fiber.Handler {

	return func(c fiber.Ctx) error {

		ctx := c.Context()

		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()

				zap.Panic(ctx, tools.BytesToString(stack))
				c.Status(http.StatusInternalServerError)
			}
		}()
		return c.Next()
	}
}
