package bootstrap

import (
	"fmt"
	"time"

	"project/internal/config"
	"project/internal/logger"
)

func initLog(cfg *config.LogConfig) (*logger.Logger, error) {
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

	l, err := logger.New(logcfg)
	if err != nil {
		return nil, fmt.Errorf("init logger error: %w", err)
	}

	return l, nil
}

func syncLog(l *logger.Logger) {
	if l != nil {
		l.Sync()
	}
}
