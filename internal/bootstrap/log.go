package bootstrap

import (
	"fmt"
	"project/internal/config"
	"project/pkg/zap"
	"time"
)

func initLog(cfg *config.LogConfig) error {

	logcfg := zap.LogConfig{
		Dir:          cfg.Dir,
		GlobalFormat: cfg.GlobalFormat,
		Configs:      make([]zap.LoggerConfig, 0, len(cfg.Configs)),
	}

	for _, c := range cfg.Configs {
		logcfg.Configs = append(logcfg.Configs, zap.LoggerConfig{
			FileName:     c.Filename,
			Format:       c.Format,
			Layout:       time.DateTime,
			LevelName:    c.LevelName,
			MaxAge:       c.MaxAge,
			RotationTime: c.RotationHours,
		})
	}
	err := zap.InitLog(logcfg)
	if err != nil {
		return fmt.Errorf("init logger error: %w", err)
	}

	return nil
}

func syncLog() { zap.Sync() }
