package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Min 返回两个整数中的最小值
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max 返回两个整数中的最大值
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp 将值限制在指定范围内
func Clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// GetCurrentTimestamp 获取当前时间戳(秒)
func GetCurrentTimestamp() int64 {
	return time.Now().Unix()
}

// GetCurrentTimestampMs 获取当前时间戳(毫秒)
func GetCurrentTimestampMs() int64 {
	return time.Now().UnixNano() / int64(time.Millisecond)
}

// FormatDuration 格式化持续时间
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.1fm", d.Minutes())
	}
	return fmt.Sprintf("%.1fh", d.Hours())
}

// ParseDuration 解析持续时间字符串
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// GenerateID 生成随机ID
func GenerateID(length int) string {
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		// 如果随机数生成失败，使用时间戳作为后备
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// IsValidUserID 验证用户ID格式
func IsValidUserID(userID string) bool {
	if len(userID) == 0 || len(userID) > 64 {
		return false
	}
	
	// 检查是否包含有效字符
	for _, r := range userID {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || 
			 (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return false
		}
	}
	
	return true
}

// SafeParseInt 安全解析整数
func SafeParseInt(s string, defaultValue int) int {
	if value, err := strconv.Atoi(s); err == nil {
		return value
	}
	return defaultValue
}

// SafeParseInt64 安全解析64位整数
func SafeParseInt64(s string, defaultValue int64) int64 {
	if value, err := strconv.ParseInt(s, 10, 64); err == nil {
		return value
	}
	return defaultValue
}

// TruncateString 截断字符串
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength] + "..."
}

// SanitizeString 清理字符串
func SanitizeString(s string) string {
	// 移除前后空格
	s = strings.TrimSpace(s)
	
	// 替换多个连续空格为单个空格
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	
	return s
}

// CalculatePercentage 计算百分比
func CalculatePercentage(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

// RoundToDecimal 四舍五入到指定小数位
func RoundToDecimal(value float64, decimals int) float64 {
	multiplier := 1.0
	for i := 0; i < decimals; i++ {
		multiplier *= 10
	}
	return float64(int(value*multiplier+0.5)) / multiplier
}

// TimeRange 时间范围
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// NewTimeRange 创建时间范围
func NewTimeRange(start, end time.Time) *TimeRange {
	return &TimeRange{Start: start, End: end}
}

// Contains 检查时间是否在范围内
func (tr *TimeRange) Contains(t time.Time) bool {
	return !t.Before(tr.Start) && !t.After(tr.End)
}

// Duration 获取时间范围的持续时间
func (tr *TimeRange) Duration() time.Duration {
	return tr.End.Sub(tr.Start)
}

// Retry 重试机制
type Retry struct {
	MaxAttempts int
	Delay       time.Duration
	BackoffRate float64
}

// NewRetry 创建重试配置
func NewRetry(maxAttempts int, delay time.Duration, backoffRate float64) *Retry {
	return &Retry{
		MaxAttempts: maxAttempts,
		Delay:       delay,
		BackoffRate: backoffRate,
	}
}

// Execute 执行带重试的操作
func (r *Retry) Execute(operation func() error) error {
	var lastErr error
	delay := r.Delay
	
	for attempt := 1; attempt <= r.MaxAttempts; attempt++ {
		if err := operation(); err != nil {
			lastErr = err
			
			if attempt == r.MaxAttempts {
				break
			}
			
			time.Sleep(delay)
			delay = time.Duration(float64(delay) * r.BackoffRate)
		} else {
			return nil
		}
	}
	
	return fmt.Errorf("operation failed after %d attempts: %w", r.MaxAttempts, lastErr)
}

// BatchProcessor 批处理器
type BatchProcessor struct {
	BatchSize int
	Processor func([]interface{}) error
}

// NewBatchProcessor 创建批处理器
func NewBatchProcessor(batchSize int, processor func([]interface{}) error) *BatchProcessor {
	return &BatchProcessor{
		BatchSize: batchSize,
		Processor: processor,
	}
}

// Process 处理数据
func (bp *BatchProcessor) Process(items []interface{}) error {
	for i := 0; i < len(items); i += bp.BatchSize {
		end := i + bp.BatchSize
		if end > len(items) {
			end = len(items)
		}
		
		batch := items[i:end]
		if err := bp.Processor(batch); err != nil {
			return fmt.Errorf("batch processing failed at index %d: %w", i, err)
		}
	}
	
	return nil
}