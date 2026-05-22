package bootstrap

import (
	"fmt"
	"time"

	"project/internal/config"
	"project/internal/logger"
)

func initLog(cfg *config.LogConfig) error {
	logcfg := logger.LogConfig{
		Dir:          cfg.Dir,
		GlobalFormat: cfg.GlobalFormat,
		Configs:      make([]logger.LoggerConfig, 0, len(cfg.Configs)),
	}

	for _, c := range cfg.Configs {
		logcfg.Configs = append(logcfg.Configs, logger.LoggerConfig{
			FileName:     c.Filename,
			Format:       c.Format,
			Layout:       time.DateTime,
			LevelName:    c.LevelName,
			MaxAge:       c.MaxAge,
			RotationTime: c.RotationHours,
		})
	}

	err := logger.InitLog(logcfg)
	if err != nil {
		return fmt.Errorf("init logger error: %w", err)
	}

	return nil
}

func syncLog() {
	logger.Sync()
}
