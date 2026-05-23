package bootstrap

import (
	"fmt"

	"gorm.io/gorm"

	"project/internal/config"
	"project/internal/logger"
	"project/internal/metrics"
	"project/internal/service"
)

type AppDependencies struct {
	PgDB        *gorm.DB
	SQLiteDB    *gorm.DB
	Logger      *logger.Logger
	Metrics     *metrics.Metrics
	UserService *service.UserService
	ItemService *service.ItemService
}

func Init(cfg *config.Config) (*AppDependencies, error) {
	l, err := initLog(&cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("init_log_err:%v", err)
	}

	pgDB, sqliteDB, err := initDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("init_database_err:%v", err)
	}

	m := initMetrics(cfg)

	deps := &AppDependencies{
		PgDB:     pgDB,
		SQLiteDB: sqliteDB,
		Logger:   l,
		Metrics:  m,
	}

	initAppServices(cfg, deps)

	return deps, nil
}

func Close(cfg *config.Config, l *logger.Logger) {
	closeDatabase(cfg)
	syncLog(l)
}
