package middleware

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const requestIDKey = "trace_id"

// RequestIDConfig 请求 ID 中间件配置
type RequestIDConfig struct {
	// Header 请求头名称，默认 X-Request-ID
	Header string
}

// RequestIDConfigDefault 默认配置
var RequestIDConfigDefault = RequestIDConfig{
	Header: "X-Request-ID",
}

// RequestID 返回请求 ID 中间件
func RequestID(cfg ...RequestIDConfig) fiber.Handler {
	config := RequestIDConfigDefault
	if len(cfg) > 0 {
		config = cfg[0]
	}
	if config.Header == "" {
		config.Header = RequestIDConfigDefault.Header
	}

	return func(c fiber.Ctx) error {
		// 获取客户端携带的 request_id
		requestID := c.Get(config.Header)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// 将 request_id 存入 context
		ctx := context.WithValue(c.Context(), requestIDKey, requestID)

		// 设置到 fiber.Ctx
		c.SetContext(ctx)

		return c.Next()
	}
}

// GetRequestID 从 context 中获取 request ID
func GetRequestID(ctx context.Context) string {
	if rid, ok := ctx.Value(requestIDKey).(string); ok {
		return rid
	}
	return ""
}

// GetRequestIDFromCtx 从 fiber.Ctx 中获取 request ID
func GetRequestIDFromCtx(c fiber.Ctx) string {
	return GetRequestID(c.Context())
}
