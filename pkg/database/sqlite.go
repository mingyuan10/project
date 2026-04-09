package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var sqliteDB *gorm.DB

type SqliteCfg struct {
	Path            string `mapstructure:"path"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime int    `mapstructure:"conn_max_idle_time"`
}

// InitSQLite 初始化 SQLite 数据库连接
func InitSQLite(sqliteCfg SqliteCfg) error {

	dbPath := sqliteCfg.Path
	if dbPath == "" {
		return fmt.Errorf("sqlite database path is required")
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create sqlite directory: %w", err)
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var err error
	sqliteDB, err = gorm.Open(sqlite.Open(dbPath), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to sqlite: %w", err)
	}

	sqlDB, err := sqliteDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(sqliteCfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(sqliteCfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(sqliteCfg.ConnMaxLifetime) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(sqliteCfg.ConnMaxIdleTime) * time.Second)

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping sqlite: %w", err)
	}

	log.Printf("SQLite connected: %s", dbPath)
	return nil
}

// GetSQLiteDB 获取 SQLite 数据库实例
func GetSQLiteDB() *gorm.DB {
	return sqliteDB
}

// CloseSQLite 关闭 SQLite 数据库连接
func CloseSQLite() {
	if sqliteDB != nil {
		sqlDB, err := sqliteDB.DB()
		if err != nil {
			log.Printf("Failed to get sql.DB: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("Failed to close sqlite: %v", err)
			return
		}
		log.Println("SQLite closed")
	}
}

// HealthCheckSQLite 检查 SQLite 数据库健康状态
func HealthCheckSQLite() error {
	if sqliteDB == nil {
		return fmt.Errorf("sqlite is not initialized")
	}

	sqlDB, err := sqliteDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	return sqlDB.Ping()
}

// AutoMigrateSQLite 自动迁移 SQLite 数据库表结构
func AutoMigrateSQLite(dst ...interface{}) error {
	if sqliteDB == nil {
		return fmt.Errorf("sqlite is not initialized")
	}
	return sqliteDB.AutoMigrate(dst...)
}

// WithContextSQLite 创建带有上下文的 SQLite 数据库会话
func WithContextSQLite(ctx context.Context) *gorm.DB {
	if sqliteDB == nil {
		return nil
	}
	return sqliteDB.WithContext(ctx)
}
