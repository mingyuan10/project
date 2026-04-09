package bootstrap

import (
	"fmt"
	"log"

	"project/internal/config"
	"project/internal/model"
	"project/internal/router"
	"project/pkg/database"
)

// initDatabase 初始化数据库
func initDatabase(cfg *config.Config, res *router.Resources) error {
	if cfg.Use.IsPostgresEnabled() {
		log.Println("Initializing PostgreSQL...")

		pgCfg := database.PgConfig{
			Host:            cfg.Postgres.Host,
			Port:            cfg.Postgres.Port,
			User:            cfg.Postgres.User,
			Password:        cfg.Postgres.Password,
			DBName:          cfg.Postgres.DBName,
			SSLMode:         cfg.Postgres.SSLMode,
			MaxOpenConns:    cfg.Postgres.MaxOpenConns,
			MaxIdleConns:    cfg.Postgres.MaxIdleConns,
			ConnMaxLifetime: cfg.Postgres.ConnMaxLifetime,
			ConnMaxIdleTime: cfg.Postgres.ConnMaxIdleTime,
		}
		err := database.InitPgsql(pgCfg)
		if err != nil {
			return fmt.Errorf("Warning: PostgreSQL init failed: %v", err)
		} else {
			res.PgDB = database.GetDB()
			log.Println("PostgreSQL initialized")
		}
	}

	if cfg.Use.IsSQLiteEnabled() {
		log.Println("Initializing SQLite...")

		sqliteCfg := database.SqliteCfg{
			Path:            cfg.SQLite.Path,
			MaxOpenConns:    cfg.SQLite.MaxOpenConns,
			MaxIdleConns:    cfg.SQLite.MaxIdleConns,
			ConnMaxLifetime: cfg.SQLite.ConnMaxLifetime,
			ConnMaxIdleTime: cfg.SQLite.ConnMaxIdleTime,
		}

		err := database.InitSQLite(sqliteCfg)
		if err != nil {
			log.Printf("Warning: SQLite init failed: %v", err)
		} else {
			res.SQLiteDB = database.GetSQLiteDB()
			log.Println("SQLite initialized")
		}
	}

	return nil
}

// closeDatabase 关闭数据库连接
func closeDatabase(cfg *config.Config) {
	if cfg.Use.IsPostgresEnabled() {
		database.Close()
	}
	if cfg.Use.IsSQLiteEnabled() {
		database.CloseSQLite()
	}
}

// Migrate 执行数据库迁移
func Migrate(cfg *config.Config) {
	if cfg.Use.IsPostgresEnabled() {
		log.Println("Running PostgreSQL migrations...")
		err := database.AutoMigrate(&model.User{}, &model.Item{})
		if err != nil {
			log.Printf("Warning: PostgreSQL migration failed: %v", err)
		} else {
			log.Println("PostgreSQL migrations completed")
		}
	}

	if cfg.Use.IsSQLiteEnabled() {
		log.Println("Running SQLite migrations...")
		err := database.AutoMigrateSQLite(&model.User{}, &model.Item{})
		if err != nil {
			log.Printf("Warning: SQLite migration failed: %v", err)
		} else {
			log.Println("SQLite migrations completed")
		}
	}
}

// healthCheckDatabase 检查数据库健康状态
func healthCheckDatabase(cfg *config.Config, status map[string]string) {
	if cfg.Use.IsPostgresEnabled() {
		if err := database.HealthCheck(); err != nil {
			status["postgres"] = "disconnected: " + err.Error()
		} else {
			status["postgres"] = "connected"
		}
	}

	if cfg.Use.IsSQLiteEnabled() {
		if err := database.HealthCheckSQLite(); err != nil {
			status["sqlite"] = "disconnected: " + err.Error()
		} else {
			status["sqlite"] = "connected"
		}
	}
}
