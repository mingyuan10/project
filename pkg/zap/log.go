package zap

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

var (
	logger  *zap.Logger
	baseDir string
)

func InitLog(logcfg LogConfig) error {

	// 1、初始化日志core
	coreList := make([]zapcore.Core, 0, 4)
	for _, levelCfg := range logcfg.Configs {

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

		core, err := newCore(logcfg.Dir, levelCfg, logcfg.GlobalFormat, zapcoreLevel)
		if err != nil {
			return fmt.Errorf("init_%s_core_err:%v", levelCfg.LevelName, err)
		}
		coreList = append(coreList, core)
	}

	core := zapcore.NewTee(coreList...)
	logger = zap.New(core)

	// 2、获取项目根目录路径
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get_work_dir_err:%v", err)
	}
	baseDir = wd

	return nil
}

func Sync() {
	if logger != nil {
		logger.Sync()
	}
}

func newCore(dir string, cfg LoggerConfig, globalFormat string, zapCoreLevel zapcore.Level) (zapcore.Core, error) {
	encoding := NewEncoder(&cfg, globalFormat)
	core, err := NewCore(dir, &cfg, encoding, zapCoreLevel)
	if err != nil {
		return nil, fmt.Errorf("init_info_core_err:%v", err)
	}

	return core, nil
}

func Info(ctx context.Context, args ...any) {
	if logger == nil {
		return
	}
	logger.Info(BuildLogLine(ctx, args))
}

func Error(ctx context.Context, args ...any) {
	if logger == nil {
		return
	}
	logger.Error(BuildLogLine(ctx, args))
}

func Panic(ctx context.Context, args ...any) {
	if logger == nil {
		return
	}
	logger.Warn(BuildLogLine(ctx, args))
}

func Init(ctx context.Context, args ...any) {
	if logger == nil {
		return
	}
	logger.Debug(BuildLogLine(ctx, args))
}

// BuildLogLine 将 Context 信息和业务参数直接拼接成一个完整的文本行
func BuildLogLine(ctx context.Context, args ...any) string {
	var sb strings.Builder

	// 1. 预估容量：Caller(20) + Context(40) + args(每个约8)
	// 适当调大初始容量减少扩容次数
	sb.Grow(128 + len(args)*10)

	// 2. 获取调用者的信息 (文件名和行号)
	// skip=2: 0是Caller自己, 1是BuildLogLine, 2是调用BuildLogLine的包装函数(如Log.Info)
	_, file, line, ok := runtime.Caller(2)
	if ok {
		sb.WriteByte('[')

		filePath, err := filepath.Rel(baseDir, file)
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

	// 4. 写入 Context 信息 (TraceID, UserID)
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

	// 5. 写入具体的业务消息 (整合 FastConcat 逻辑)
	sb.WriteString("msg:")
	for _, v := range args {
		// 为了阅读方便，参数之间可以加个空格，如果不需要可以删掉
		// sb.WriteByte(' ')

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
			// 依然提供兜底，处理 map, struct 等
			fmt.Fprint(&sb, x)
		}
	}

	return sb.String()
}
