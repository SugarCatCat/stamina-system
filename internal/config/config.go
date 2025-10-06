package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Redis   RedisConfig   `mapstructure:"redis"`
	Stamina StaminaConfig `mapstructure:"stamina"`
	Log     LogConfig     `mapstructure:"log"`
	Metrics MetricsConfig `mapstructure:"metrics"`
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Endpoints    []string      `mapstructure:"endpoints"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// StaminaConfig 体力系统配置
type StaminaConfig struct {
	MaxStaminaA int           `mapstructure:"max_stamina_a"`
	MaxStaminaB int           `mapstructure:"max_stamina_b"`
	RegenRate   time.Duration `mapstructure:"regen_rate"`
	DefaultTTL  time.Duration `mapstructure:"default_ttl"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	OutputPath string `mapstructure:"output_path"`
}

// MetricsConfig 监控配置
type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Path    string `mapstructure:"path"`
	Port    int    `mapstructure:"port"`
}

// Manager 配置管理器
type Manager struct {
	config *Config
	viper  *viper.Viper
}

// NewManager 创建配置管理器
func NewManager() *Manager {
	return &Manager{
		viper: viper.New(),
	}
}

// Load 加载配置文件
func (m *Manager) Load(configPath string) error {
	m.viper.SetConfigFile(configPath)
	m.viper.AutomaticEnv()

	// 设置默认值
	m.setDefaults()

	if err := m.viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{}
	if err := m.viper.Unmarshal(config); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := m.validate(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	m.config = config
	return nil
}

// Get 获取配置
func (m *Manager) Get() *Config {
	return m.config
}

// setDefaults 设置默认配置值
func (m *Manager) setDefaults() {
	// 服务器默认配置
	m.viper.SetDefault("server.host", "0.0.0.0")
	m.viper.SetDefault("server.port", 8080)
	m.viper.SetDefault("server.read_timeout", "30s")
	m.viper.SetDefault("server.write_timeout", "30s")
	m.viper.SetDefault("server.idle_timeout", "60s")

	// Redis默认配置
	m.viper.SetDefault("redis.endpoints", []string{"localhost:6379"})
	m.viper.SetDefault("redis.password", "")
	m.viper.SetDefault("redis.db", 0)
	m.viper.SetDefault("redis.pool_size", 100)
	m.viper.SetDefault("redis.min_idle_conns", 10)
	m.viper.SetDefault("redis.dial_timeout", "5s")
	m.viper.SetDefault("redis.read_timeout", "3s")
	m.viper.SetDefault("redis.write_timeout", "3s")

	// 体力系统默认配置
	m.viper.SetDefault("stamina.max_stamina_a", 240)
	m.viper.SetDefault("stamina.max_stamina_b", 480)
	m.viper.SetDefault("stamina.regen_rate", "60s")
	m.viper.SetDefault("stamina.default_ttl", "24h")

	// 日志默认配置
	m.viper.SetDefault("log.level", "info")
	m.viper.SetDefault("log.format", "json")
	m.viper.SetDefault("log.output_path", "stdout")

	// 监控默认配置
	m.viper.SetDefault("metrics.enabled", true)
	m.viper.SetDefault("metrics.path", "/metrics")
	m.viper.SetDefault("metrics.port", 9090)
}

// validate 验证配置
func (m *Manager) validate(config *Config) error {
	// 验证服务器配置
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return errors.New("server port must be between 1 and 65535")
	}

	// 验证Redis配置
	if len(config.Redis.Endpoints) == 0 {
		return errors.New("redis endpoints cannot be empty")
	}
	if config.Redis.PoolSize <= 0 {
		return errors.New("redis pool size must be positive")
	}

	// 验证体力系统配置
	if config.Stamina.MaxStaminaA <= 0 {
		return errors.New("max_stamina_a must be positive")
	}
	if config.Stamina.MaxStaminaB <= 0 {
		return errors.New("max_stamina_b must be positive")
	}
	if config.Stamina.RegenRate <= 0 {
		return errors.New("regen_rate must be positive")
	}

	// 验证日志配置
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true, "fatal": true,
	}
	if !validLogLevels[config.Log.Level] {
		return errors.New("invalid log level")
	}

	validLogFormats := map[string]bool{
		"json": true, "console": true,
	}
	if !validLogFormats[config.Log.Format] {
		return errors.New("invalid log format")
	}

	// 验证监控配置
	if config.Metrics.Enabled && (config.Metrics.Port <= 0 || config.Metrics.Port > 65535) {
		return errors.New("metrics port must be between 1 and 65535")
	}

	return nil
}

// GetServerAddr 获取服务器地址
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// GetMetricsAddr 获取监控地址
func (c *Config) GetMetricsAddr() string {
	return fmt.Sprintf(":%d", c.Metrics.Port)
}

// IsClusterMode 判断是否为Redis集群模式
func (c *Config) IsClusterMode() bool {
	return len(c.Redis.Endpoints) > 1
}