package bootstrap

import (
	"fmt"
	"log"

	"gorm.io/gorm"

	"project/internal/config"
	"project/internal/database"
	"project/internal/model"
	"project/internal/repository"
	"project/internal/service"
)

type AppDependencies struct {
	PgDB        *gorm.DB
	SQLiteDB    *gorm.DB
	UserService *service.UserService
	ItemService *service.ItemService
}

func initDatabase(cfg *config.Config) (pgDB *gorm.DB, sqliteDB *gorm.DB, err error) {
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
		db, derr := database.InitPgsql(pgCfg)
		if derr != nil {
			return nil, nil, fmt.Errorf("Warning: PostgreSQL init failed: %v", derr)
		}
		pgDB = db
		log.Println("PostgreSQL initialized")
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

		db, derr := database.InitSQLite(sqliteCfg)
		if derr != nil {
			log.Printf("Warning: SQLite init failed: %v", derr)
		} else {
			sqliteDB = db
			log.Println("SQLite initialized")
		}
	}

	return pgDB, sqliteDB, nil
}

func closeDatabase(cfg *config.Config) {
}

func getPrimaryDB(cfg *config.Config, pgDB, sqliteDB *gorm.DB) *gorm.DB {
	if pgDB != nil {
		return pgDB
	}
	return sqliteDB
}

func initAppServices(cfg *config.Config, deps *AppDependencies) {
	db := getPrimaryDB(cfg, deps.PgDB, deps.SQLiteDB)
	if db == nil {
		return
	}

	userRepo := repository.NewUserRepository(db)
	itemRepo := repository.NewItemRepository(db)

	deps.UserService = service.NewUserService(userRepo)
	deps.ItemService = service.NewItemService(itemRepo)
}

func Migrate(cfg *config.Config) {
	if cfg.Use.IsPostgresEnabled() {
		log.Println("Running PostgreSQL migrations...")
		pgCfg := database.PgConfig{
			Host:     cfg.Postgres.Host,
			Port:     cfg.Postgres.Port,
			User:     cfg.Postgres.User,
			Password: cfg.Postgres.Password,
			DBName:   cfg.Postgres.DBName,
			SSLMode:  cfg.Postgres.SSLMode,
		}
		db, err := database.InitPgsql(pgCfg)
		if err != nil {
			log.Printf("Warning: PostgreSQL migration failed: %v", err)
			return
		}
		if err := db.AutoMigrate(&model.User{}, &model.Item{}); err != nil {
			log.Printf("Warning: PostgreSQL migration failed: %v", err)
		} else {
			log.Println("PostgreSQL migrations completed")
		}
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}

	if cfg.Use.IsSQLiteEnabled() {
		log.Println("Running SQLite migrations...")
		sqliteCfg := database.SqliteCfg{
			Path: cfg.SQLite.Path,
		}
		db, err := database.InitSQLite(sqliteCfg)
		if err != nil {
			log.Printf("Warning: SQLite migration failed: %v", err)
			return
		}
		if err := db.AutoMigrate(&model.User{}, &model.Item{}); err != nil {
			log.Printf("Warning: SQLite migration failed: %v", err)
		} else {
			log.Println("SQLite migrations completed")
		}
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
}
