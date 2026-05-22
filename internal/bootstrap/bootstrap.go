package bootstrap

import (
	"fmt"

	"project/internal/config"
)

func Init(cfg *config.Config) (*AppDependencies, error) {
	err := initLog(&cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("init_log_err:%v", err)
	}

	pgDB, sqliteDB, err := initDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("init_database_err:%v", err)
	}

	initMetrics(cfg)

	deps := &AppDependencies{
		PgDB:     pgDB,
		SQLiteDB: sqliteDB,
	}

	initAppServices(cfg, deps)

	return deps, nil
}

func Close(cfg *config.Config) {
	closeDatabase(cfg)
	syncLog()
}
