package cmd

import (
	"log"

	"github.com/spf13/cobra"

	"project/internal/bootstrap"
	"project/internal/config"
	"project/pkg/database"
)

var migrateConfigPath string

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "数据库迁移",
	Long:  `执行数据库表结构的自动迁移，创建或更新表结构。`,
	Run: func(cmd *cobra.Command, args []string) {
		runMigrate()
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.Flags().StringVar(&migrateConfigPath, "config", "", "配置文件路径")
}

func runMigrate() {
	log.Println("Loading configuration...")
	cfg := config.Load(migrateConfigPath)

	if cfg.Use.IsPostgresEnabled() {
		migratePostgreSQL(cfg)
	}

	if cfg.Use.IsSQLiteEnabled() {
		migrateSQLite(cfg)
	}

	log.Println("Migration completed successfully")
}

func migratePostgreSQL(cfg *config.Config) {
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
		log.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}
	defer database.Close()

	log.Println("Running PostgreSQL migrations...")
	bootstrap.Migrate(config.Get())
}

func migrateSQLite(cfg *config.Config) {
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
		log.Fatalf("Failed to initialize SQLite: %v", err)
	}
	defer database.CloseSQLite()

	log.Println("Running SQLite migrations...")
	bootstrap.Migrate(config.Get())
}
