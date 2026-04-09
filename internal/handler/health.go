package handler

import (
	"project/pkg/response"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	pgDB     *gorm.DB
	sqliteDB *gorm.DB
}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler(pgDB, sqliteDB *gorm.DB) *HealthHandler {
	return &HealthHandler{
		pgDB:     pgDB,
		sqliteDB: sqliteDB,
	}
}

// HandleRoot 处理根路径请求
func (h *HealthHandler) HandleRoot(c fiber.Ctx) error {

	return response.Success(c, fiber.Map{
		"message": "Welcome to the API",
		"version": "1.0.0",
	})
}

// HandleHealth 处理健康检查请求
// func (h *HealthHandler) HandleHealth(c fiber.Ctx) error {
// 	cfg := config.Get()
// 	status := bootstrap.HealthCheck(cfg)

// 	data := fiber.Map{
// 		"status": "ok",
// 	}
// 	for k, v := range status {
// 		data[k] = v
// 	}

// 	return response.Success(c, data)
// }
