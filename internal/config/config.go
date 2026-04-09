package config

import (
	"fmt"
	"log"
	"reflect"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Use        UseConfig        `mapstructure:"use"`
	Server     ServerConfig     `mapstructure:"server"`
	Postgres   PostgresConfig   `mapstructure:"postgres"`
	SQLite     SQLiteConfig     `mapstructure:"sqlite"`
	Redis      RedisConfig      `mapstructure:"redis"`
	LocalCache LocalCacheConfig `mapstructure:"local_cache"`
	Log        LogConfig        `mapstructure:"log"`
	Metrics    MetricsConfig    `mapstructure:"metrics"`
}

// UseConfig 组件选择配置
type UseConfig struct {
	Database StringOrSlice `mapstructure:"database"` // postgres, sqlite, [postgres, sqlite]
	Cache    StringOrSlice `mapstructure:"cache"`    // redis, local, [redis, local]
}

// StringOrSlice 支持 string 或 []string 类型
type StringOrSlice []string

func (s *StringOrSlice) UnmarshalText(data []byte) error {
	*s = []string{string(data)}
	return nil
}

func (s StringOrSlice) String() string {
	if len(s) == 1 {
		return s[0]
	}
	return fmt.Sprintf("%v", []string(s))
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	ReadTimeout    int    `mapstructure:"read_timeout"`
	WriteTimeout   int    `mapstructure:"write_timeout"`
	IdleTimeout    int    `mapstructure:"idle_timeout"`
	MaxHeaderBytes int    `mapstructure:"max_header_bytes"`
}

// PostgresConfig PostgreSQL 配置
type PostgresConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"name"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime int    `mapstructure:"conn_max_idle_time"`
}

// SQLiteConfig SQLite 配置
type SQLiteConfig struct {
	Path            string `mapstructure:"path"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime int    `mapstructure:"conn_max_idle_time"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdleConns int    `mapstructure:"min_idle_conns"`
	DialTimeout  int    `mapstructure:"dial_timeout"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	PoolTimeout  int    `mapstructure:"pool_timeout"`
}

// LocalCacheConfig 本地缓存配置
type LocalCacheConfig struct {
	Shards             int  `mapstructure:"shards"`
	LifeWindow         int  `mapstructure:"life_window"`
	CleanWindow        int  `mapstructure:"clean_window"`
	MaxEntriesInWindow int  `mapstructure:"max_entries_in_window"`
	MaxEntrySize       int  `mapstructure:"max_entry_size"`
	HardMaxCacheSize   int  `mapstructure:"hard_max_cache_size"`
	Verbose            bool `mapstructure:"verbose"`
}

// LogConfig 日志配置
type LogConfig struct {
	Dir          string           `mapstructure:"dir"`           // 日志根目录
	GlobalFormat string           `mapstructure:"global_format"` // 全局默认格式
	Configs      []LogLevelConfig `mapstructure:"configs"`       // 日志配置数组
}

// LogLevelConfig 日志级别配置
type LogLevelConfig struct {
	LevelName     string `mapstructure:"level_name"`     // 自定义日志级别名称
	Filename      string `mapstructure:"filename"`       // 日志文件名
	Format        string `mapstructure:"format"`         // 日志格式: json, text
	RotationHours int    `mapstructure:"rotation_hours"` // 日志轮转时间(小时), 0表示不轮转
	MaxAge        int    `mapstructure:"max_age"`        // 保留文件时长 单位：小时 <=0 表示不删除
}

// MetricsConfig Prometheus 指标配置
type MetricsConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Path      string `mapstructure:"path"`
	Namespace string `mapstructure:"namespace"`
	Subsystem string `mapstructure:"subsystem"`
}

var globalConfig *Config

// Load 加载配置文件
func Load(configPath string) *Config {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var config Config
	if err := v.Unmarshal(&config, viper.DecoderConfigOption(func(c *mapstructure.DecoderConfig) {
		c.DecodeHook = mapstructure.ComposeDecodeHookFunc(
			stringToSliceHookFunc(),
		)
	})); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	globalConfig = &config
	return &config
}

// Get 获取全局配置
func Get() *Config {
	if globalConfig == nil {
		log.Fatal("Config not loaded, call Load() first")
	}
	return globalConfig
}

// GetServerAddr 获取服务器监听地址
func (c *ServerConfig) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsPostgresEnabled 检查是否启用 PostgreSQL
func (c *UseConfig) IsPostgresEnabled() bool {
	return contains(c.Database, "postgres") || contains(c.Database, "postgresql")
}

// IsSQLiteEnabled 检查是否启用 SQLite
func (c *UseConfig) IsSQLiteEnabled() bool {
	return contains(c.Database, "sqlite")
}

// IsRedisEnabled 检查是否启用 Redis
func (c *UseConfig) IsRedisEnabled() bool {
	return contains(c.Cache, "redis")
}

// IsLocalCacheEnabled 检查是否启用本地缓存
func (c *UseConfig) IsLocalCacheEnabled() bool {
	return contains(c.Cache, "local")
}

func contains(slice StringOrSlice, val string) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

func stringToSliceHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		if f.Kind() == reflect.String && t == reflect.TypeOf(StringOrSlice{}) {
			return StringOrSlice{data.(string)}, nil
		}
		return data, nil
	}
}
