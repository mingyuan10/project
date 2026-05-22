package cmd

import (
	"log"

	"github.com/spf13/cobra"

	"project/internal/bootstrap"
	"project/internal/config"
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

	bootstrap.Migrate(cfg)

	log.Println("Migration completed successfully")
}
