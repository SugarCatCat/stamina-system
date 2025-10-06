package logger

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hildam/stamina-system/internal/config"
)

// Logger 日志接口
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	With(fields ...Field) Logger
	Sync() error
}

// Field 日志字段
type Field struct {
	Key   string
	Value interface{}
}

// SimpleLogger 简单日志实现
type SimpleLogger struct {
	logger *log.Logger
	level  string
	fields []Field
}

// NewLogger 创建日志实例
func NewLogger(cfg *config.LogConfig) (Logger, error) {
	var output *os.File
	if cfg.OutputPath == "stdout" {
		output = os.Stdout
	} else {
		file, err := os.OpenFile(cfg.OutputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, err
		}
		output = file
	}

	logger := log.New(output, "", log.LstdFlags)
	return &SimpleLogger{
		logger: logger,
		level:  cfg.Level,
		fields: make([]Field, 0),
	}, nil
}

// shouldLog 检查是否应该记录日志
func (l *SimpleLogger) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
		"fatal": 4,
	}

	currentLevel, exists := levels[l.level]
	if !exists {
		currentLevel = 1 // 默认info级别
	}

	logLevel, exists := levels[level]
	if !exists {
		return true
	}

	return logLevel >= currentLevel
}

// formatMessage 格式化消息
func (l *SimpleLogger) formatMessage(level, msg string, fields []Field) string {
	timestamp := time.Now().Format("2006-01-02T15:04:05.000Z")
	result := fmt.Sprintf("[%s] %s %s", timestamp, level, msg)

	// 添加字段
	allFields := append(l.fields, fields...)
	for _, field := range allFields {
		result += fmt.Sprintf(" %s=%v", field.Key, field.Value)
	}

	return result
}

// Debug 调试日志
func (l *SimpleLogger) Debug(msg string, fields ...Field) {
	if l.shouldLog("debug") {
		l.logger.Println(l.formatMessage("DEBUG", msg, fields))
	}
}

// Info 信息日志
func (l *SimpleLogger) Info(msg string, fields ...Field) {
	if l.shouldLog("info") {
		l.logger.Println(l.formatMessage("INFO", msg, fields))
	}
}

// Warn 警告日志
func (l *SimpleLogger) Warn(msg string, fields ...Field) {
	if l.shouldLog("warn") {
		l.logger.Println(l.formatMessage("WARN", msg, fields))
	}
}

// Error 错误日志
func (l *SimpleLogger) Error(msg string, fields ...Field) {
	if l.shouldLog("error") {
		l.logger.Println(l.formatMessage("ERROR", msg, fields))
	}
}

// Fatal 致命错误日志
func (l *SimpleLogger) Fatal(msg string, fields ...Field) {
	if l.shouldLog("fatal") {
		l.logger.Println(l.formatMessage("FATAL", msg, fields))
		os.Exit(1)
	}
}

// With 添加字段
func (l *SimpleLogger) With(fields ...Field) Logger {
	newFields := make([]Field, len(l.fields)+len(fields))
	copy(newFields, l.fields)
	copy(newFields[len(l.fields):], fields)

	return &SimpleLogger{
		logger: l.logger,
		level:  l.level,
		fields: newFields,
	}
}

// Sync 同步日志
func (l *SimpleLogger) Sync() error {
	return nil
}

// 预定义字段函数
func String(key, val string) Field {
	return Field{Key: key, Value: val}
}

func Int(key string, val int) Field {
	return Field{Key: key, Value: val}
}

func Int64(key string, val int64) Field {
	return Field{Key: key, Value: val}
}

func Float64(key string, val float64) Field {
	return Field{Key: key, Value: val}
}

func Bool(key string, val bool) Field {
	return Field{Key: key, Value: val}
}

func Error(err error) Field {
	return Field{Key: "error", Value: err.Error()}
}

func Duration(key string, val interface{}) Field {
	if d, ok := val.(time.Duration); ok {
		return Field{Key: key, Value: d.String()}
	}
	return Field{Key: key, Value: val}
}

func Any(key string, val interface{}) Field {
	return Field{Key: key, Value: val}
}
