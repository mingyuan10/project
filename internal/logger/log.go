package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	TraceIDKey string = "trace_id"
	UserIDKey  string = "user_id"
)

type Logger struct {
	zap     *zap.Logger
	baseDir string
}

func New(cfg LogConfig) (*Logger, error) {
	coreList := make([]zapcore.Core, 0, 4)
	for _, levelCfg := range cfg.Configs {
		var zapcoreLevel zapcore.Level
		switch levelCfg.LevelName {
		case "init":
			zapcoreLevel = zapcore.DebugLevel
		case "info":
			zapcoreLevel = zapcore.InfoLevel
		case "error":
			zapcoreLevel = zapcore.ErrorLevel
		case "panic":
			zapcoreLevel = zapcore.WarnLevel
		}

		core, err := newCore(cfg.Dir, levelCfg, cfg.GlobalFormat, zapcoreLevel)
		if err != nil {
			return nil, fmt.Errorf("init_%s_core_err:%v", levelCfg.LevelName, err)
		}
		coreList = append(coreList, core)
	}

	core := zapcore.NewTee(coreList...)
	l := &Logger{
		zap: zap.New(core),
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get_work_dir_err:%v", err)
	}
	l.baseDir = wd

	return l, nil
}

func (l *Logger) Sync() error {
	if l.zap != nil {
		return l.zap.Sync()
	}
	return nil
}

func newCore(dir string, cfg LoggerConfig, globalFormat string, zapCoreLevel zapcore.Level) (zapcore.Core, error) {
	encoding := NewEncoder(&cfg, globalFormat)
	core, err := NewCore(dir, &cfg, encoding, zapCoreLevel)
	if err != nil {
		return nil, fmt.Errorf("init_info_core_err:%v", err)
	}
	return core, nil
}

func (l *Logger) Info(ctx context.Context, args ...any) {
	if l.zap == nil {
		return
	}
	l.zap.Info(l.buildLogLine(ctx, args))
}

func (l *Logger) Error(ctx context.Context, args ...any) {
	if l.zap == nil {
		return
	}
	l.zap.Error(l.buildLogLine(ctx, args))
}

func (l *Logger) Panic(ctx context.Context, args ...any) {
	if l.zap == nil {
		return
	}
	l.zap.Warn(l.buildLogLine(ctx, args))
}

func (l *Logger) Init(ctx context.Context, args ...any) {
	if l.zap == nil {
		return
	}
	l.zap.Debug(l.buildLogLine(ctx, args))
}

func (l *Logger) buildLogLine(ctx context.Context, args ...any) string {
	var sb strings.Builder

	sb.Grow(128 + len(args)*10)

	_, file, line, ok := runtime.Caller(2)
	if ok {
		sb.WriteByte('[')

		filePath, err := filepath.Rel(l.baseDir, file)
		if err != nil {
			sb.WriteString(file)
		} else {
			sb.WriteString(filePath)
		}
		sb.WriteByte(':')
		sb.WriteString(strconv.Itoa(line))
		sb.WriteString("] ")
	} else {
		sb.WriteString("[unknown:0] ")
	}

	if ctx != nil {
		if tid, ok := ctx.Value(TraceIDKey).(string); ok && tid != "" {
			sb.WriteString("trace_id:")
			sb.WriteString(tid)
			sb.WriteString(" ")
		}
		if uid, ok := ctx.Value(UserIDKey).(string); ok && uid != "" {
			sb.WriteString("user_id:")
			sb.WriteString(uid)
			sb.WriteString(" ")
		}
	}

	sb.WriteString("msg:")
	for _, v := range args {
		switch x := v.(type) {
		case string:
			sb.WriteString(x)
		case int:
			sb.WriteString(strconv.Itoa(x))
		case int64:
			sb.WriteString(strconv.FormatInt(x, 10))
		case uint64:
			sb.WriteString(strconv.FormatUint(x, 10))
		case float64:
			sb.WriteString(strconv.FormatFloat(x, 'f', -1, 64))
		case bool:
			sb.WriteString(strconv.FormatBool(x))
		case []byte:
			sb.Write(x)
		case error:
			sb.WriteString(x.Error())
		default:
			fmt.Fprint(&sb, x)
		}
	}

	return sb.String()
}
