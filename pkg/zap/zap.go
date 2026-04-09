package zap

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

// 日志实现未携带压缩功能

type LogConfig struct {
	Dir          string         `json:"dir"`           // 日志文件目录
	GlobalFormat string         `json:"global_format"` // 全局日志格式
	Configs      []LoggerConfig `json:"configs"`       // 日志配置数组
}

// LoggerConfig 日志配置（合并Core和Encoder配置）
type LoggerConfig struct {

	// core config
	LevelName    string `json:"level_name"`    // 日志级别
	FileName     string `json:"file_name"`     // 日志软连接名称
	MaxAge       int    `json:"max_age"`       // 日志文件最大保存时长 单位:小时
	RotationTime int    `json:"rotation_time"` // 日志切割 时间间隔 单位:小时

	// encoder config
	Layout string `json:"layout"` // 时间格式 layout eg: "2006010215"
	Format string `json:"format"` // json or console
}

// NewCore 初始化日志写入器
// logPath: 日志文件路径
// 逻辑规则：
// 1. 如果 rotationTime <= 0，则设置为 100 年切割一次（相当于不切割）
// 2. 如果 maxAge <= 0，则设置为 100 年过期（相当于永不删除）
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
