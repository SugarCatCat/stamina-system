package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/hildam/stamina-system/internal/config"
)

// Client Redis客户端接口（简化版）
type Client interface {
	HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error)
	HMSet(ctx context.Context, key string, values ...interface{}) error
	Expire(ctx context.Context, key string, expiration time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Ping(ctx context.Context) error
	Pipeline() Pipeliner
	Watch(ctx context.Context, fn func(Tx) error, keys ...string) error
	Close() error
}

// Pipeliner 管道接口
type Pipeliner interface {
	HMGet(ctx context.Context, key string, fields ...string)
	HMSet(ctx context.Context, key string, values ...interface{})
	Expire(ctx context.Context, key string, expiration time.Duration)
	Exec(ctx context.Context) error
}

// Tx 事务接口
type Tx interface {
	HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error)
	HMSet(ctx context.Context, key string, values ...interface{}) error
	Expire(ctx context.Context, key string, expiration time.Duration) error
}

// MockClient 模拟Redis客户端（用于开发和测试）
type MockClient struct {
	data map[string]map[string]string
}

// NewClient 创建Redis客户端
func NewClient(cfg *config.RedisConfig) (Client, error) {
	// 简化实现，返回模拟客户端
	// 在实际项目中，这里应该创建真实的Redis连接
	return &MockClient{
		data: make(map[string]map[string]string),
	}, nil
}

// 实现Client接口方法
func (c *MockClient) HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error) {
	result := make([]interface{}, len(fields))
	if hash, exists := c.data[key]; exists {
		for i, field := range fields {
			if value, ok := hash[field]; ok {
				result[i] = value
			}
		}
	}
	return result, nil
}

func (c *MockClient) HMSet(ctx context.Context, key string, values ...interface{}) error {
	if c.data[key] == nil {
		c.data[key] = make(map[string]string)
	}

	for i := 0; i < len(values); i += 2 {
		if i+1 < len(values) {
			field := fmt.Sprintf("%v", values[i])
			value := fmt.Sprintf("%v", values[i+1])
			c.data[key][field] = value
		}
	}
	return nil
}

func (c *MockClient) Expire(ctx context.Context, key string, expiration time.Duration) error {
	// 简化实现，不处理过期
	return nil
}

func (c *MockClient) Del(ctx context.Context, keys ...string) error {
	for _, key := range keys {
		delete(c.data, key)
	}
	return nil
}

func (c *MockClient) Ping(ctx context.Context) error {
	return nil
}

func (c *MockClient) Pipeline() Pipeliner {
	return &MockPipeliner{client: c}
}

func (c *MockClient) Watch(ctx context.Context, fn func(Tx) error, keys ...string) error {
	tx := &MockTx{client: c}
	return fn(tx)
}

func (c *MockClient) Close() error {
	return nil
}

// MockPipeliner 模拟管道
type MockPipeliner struct {
	client   *MockClient
	commands []func() error
}

func (p *MockPipeliner) HMGet(ctx context.Context, key string, fields ...string) {
	// 简化实现
}

func (p *MockPipeliner) HMSet(ctx context.Context, key string, values ...interface{}) {
	p.commands = append(p.commands, func() error {
		return p.client.HMSet(ctx, key, values...)
	})
}

func (p *MockPipeliner) Expire(ctx context.Context, key string, expiration time.Duration) {
	p.commands = append(p.commands, func() error {
		return p.client.Expire(ctx, key, expiration)
	})
}

func (p *MockPipeliner) Exec(ctx context.Context) error {
	for _, cmd := range p.commands {
		if err := cmd(); err != nil {
			return err
		}
	}
	return nil
}

// MockTx 模拟事务
type MockTx struct {
	client *MockClient
}

func (tx *MockTx) HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error) {
	return tx.client.HMGet(ctx, key, fields...)
}

func (tx *MockTx) HMSet(ctx context.Context, key string, values ...interface{}) error {
	return tx.client.HMSet(ctx, key, values...)
}

func (tx *MockTx) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return tx.client.Expire(ctx, key, expiration)
}

// HealthChecker Redis健康检查器
type HealthChecker struct {
	client Client
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker(client Client) *HealthChecker {
	return &HealthChecker{client: client}
}

// Check 执行健康检查
func (h *HealthChecker) Check(ctx context.Context) error {
	return h.client.Ping(ctx)
}

// IsHealthy 检查是否健康
func (h *HealthChecker) IsHealthy(ctx context.Context) bool {
	return h.Check(ctx) == nil
}

// PoolStats 连接池统计信息
type PoolStats struct {
	Hits       uint32 `json:"hits"`        // 命中次数
	Misses     uint32 `json:"misses"`      // 未命中次数
	Timeouts   uint32 `json:"timeouts"`    // 超时次数
	TotalConns uint32 `json:"total_conns"` // 总连接数
	IdleConns  uint32 `json:"idle_conns"`  // 空闲连接数
	StaleConns uint32 `json:"stale_conns"` // 过期连接数
}

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries int           // 最大重试次数
	MinDelay   time.Duration // 最小延迟
	MaxDelay   time.Duration // 最大延迟
}

// DefaultRetryConfig 默认重试配置
var DefaultRetryConfig = &RetryConfig{
	MaxRetries: 3,
	MinDelay:   100 * time.Millisecond,
	MaxDelay:   1 * time.Second,
}

// WithRetry 带重试的Redis操作
func WithRetry(ctx context.Context, config *RetryConfig, operation func() error) error {
	if config == nil {
		config = DefaultRetryConfig
	}

	var lastErr error
	for i := 0; i <= config.MaxRetries; i++ {
		if err := operation(); err != nil {
			lastErr = err

			// 如果是最后一次重试，直接返回错误
			if i == config.MaxRetries {
				break
			}

			// 计算延迟时间
			delay := config.MinDelay
			if i > 0 {
				delay = time.Duration(i) * config.MinDelay
				if delay > config.MaxDelay {
					delay = config.MaxDelay
				}
			}

			// 等待后重试
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				continue
			}
		} else {
			return nil
		}
	}

	return fmt.Errorf("operation failed after %d retries: %w", config.MaxRetries, lastErr)
}
