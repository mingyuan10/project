package router

import (
	"github.com/allegro/bigcache/v3"
	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Resources 资源集合
type Resources struct {
	PgDB       *gorm.DB
	SQLiteDB   *gorm.DB
	Redis      *redis.Client
	LocalCache *bigcache.BigCache
}

// Setup 配置并返回 Fiber 应用
func NewRouter(resources *Resources, app *fiber.App) {

	// 注册健康检查路由
	registerHealthRoutes(app, resources.PgDB, resources.SQLiteDB)

	// API 路由组
	api := app.Group("/api")

	// 注册用户路由
	registerUserRoutes(api, resources.PgDB)

}
