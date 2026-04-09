package middleware

import (
	"github.com/gofiber/fiber/v3"
)

// AuthMiddleware is a simple authentication middleware
func AuthMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// 获取 Authorization header
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: missing token",
			})
		}

		// TODO: 实现实际的 token 验证逻辑
		// 示例：验证 Bearer token
		// if !isValidToken(token) {
		//     return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		//         "error": "Unauthorized: invalid token",
		//     })
		// }

		// 继续处理请求
		return c.Next()
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

// LoggerMiddleware logs request information
func LoggerMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// TODO: 实现请求日志记录
		// log.Printf("%s %s", c.Method(), c.Path())
		return c.Next()
	}
}
