package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LogConfig struct {
	Dir          string         `json:"dir"`
	GlobalFormat string         `json:"global_format"`
	Configs      []LoggerConfig `json:"configs"`
}

type LoggerConfig struct {
	LevelName    string `json:"level_name"`
	FileName     string `json:"file_name"`
	MaxAge       int    `json:"max_age"`
	RotationTime int    `json:"rotation_time"`
	Layout       string `json:"layout"`
	Format       string `json:"format"`
}

type zapLevelFunc func(lvl zapcore.Level) bool

func NewCore(dir string, cfg *LoggerConfig, encoder zapcore.Encoder, zapCoreLevel zapcore.Level) (zapcore.Core, error) {
	if cfg == nil {
		return nil, errors.New("core config is nil")
	}

	var rotationTime time.Duration
	if cfg.RotationTime <= 0 {
		rotationTime = 100 * 365 * 24 * time.Hour
	} else {
		rotationTime = time.Duration(cfg.RotationTime) * time.Hour
	}

	var maxAge time.Duration
	if cfg.MaxAge <= 0 {
		maxAge = 100 * 365 * 24 * time.Hour
	} else {
		maxAge = time.Duration(cfg.MaxAge) * time.Hour
	}

	opts := []rotatelogs.Option{
		rotatelogs.WithMaxAge(maxAge),
		rotatelogs.WithRotationTime(rotationTime),
	}

	if len(cfg.FileName) > 0 {
		opts = append(opts, rotatelogs.WithLinkName(cfg.FileName))
	}

	logPath := filepath.Join(dir, cfg.LevelName, cfg.LevelName+"-%Y%m%d.log")

	if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
		return nil, fmt.Errorf("create_log_dir_error: %v", err)
	}

	writer, err := rotatelogs.New(logPath, opts...)
	if err != nil {
		return nil, fmt.Errorf("init_%s_logger_error: %v", cfg.FileName, err)
	}

	core := zapcore.NewCore(encoder, zapcore.AddSync(writer), zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl == zapCoreLevel
	}))

	return core, nil
}

func NewEncoder(cfg *LoggerConfig, globalFormat string) zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.DateTime)
	encoderConfig.LevelKey = ""

	format := globalFormat
	if cfg != nil && len(cfg.Format) != 0 {
		format = cfg.Format
	}

	var encoder zapcore.Encoder
	switch format {
	case "json":
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	case "console":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	default:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	return encoder
}
