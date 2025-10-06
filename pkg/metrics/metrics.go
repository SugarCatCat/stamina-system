package metrics

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Metrics 监控指标（简化版）
type Metrics struct {
	// 性能指标
	RequestDuration *HistogramVec // 请求耗时
	RequestCount    *CounterVec   // 请求总数
	ErrorCount      *CounterVec   // 错误总数

	// 业务指标
	ActiveUsers        *Gauge      // 活跃用户数
	StaminaConsumption *CounterVec // 体力消耗总量
	StaminaTransfer    *CounterVec // 体力转移总量

	// 系统指标
	RedisConnections *Gauge // Redis连接数
	CPUUsage         *Gauge // CPU使用率
	MemoryUsage      *Gauge // 内存使用率
	GoroutineCount   *Gauge // 协程数量

	mu sync.RWMutex
}

// CounterVec 计数器向量
type CounterVec struct {
	counters map[string]*Counter
	mu       sync.RWMutex
}

// Counter 计数器
type Counter struct {
	value float64
	mu    sync.RWMutex
}

// HistogramVec 直方图向量
type HistogramVec struct {
	histograms map[string]*Histogram
	mu         sync.RWMutex
}

// Histogram 直方图
type Histogram struct {
	sum   float64
	count uint64
	mu    sync.RWMutex
}

// Gauge 仪表盘
type Gauge struct {
	value float64
	mu    sync.RWMutex
}

// NewMetrics 创建监控指标
func NewMetrics() *Metrics {
	return &Metrics{
		RequestDuration:    NewHistogramVec(),
		RequestCount:       NewCounterVec(),
		ErrorCount:         NewCounterVec(),
		ActiveUsers:        NewGauge(),
		StaminaConsumption: NewCounterVec(),
		StaminaTransfer:    NewCounterVec(),
		RedisConnections:   NewGauge(),
		CPUUsage:           NewGauge(),
		MemoryUsage:        NewGauge(),
		GoroutineCount:     NewGauge(),
	}
}

// NewCounterVec 创建计数器向量
func NewCounterVec() *CounterVec {
	return &CounterVec{
		counters: make(map[string]*Counter),
	}
}

// NewCounter 创建计数器
func NewCounter() *Counter {
	return &Counter{}
}

// NewHistogramVec 创建直方图向量
func NewHistogramVec() *HistogramVec {
	return &HistogramVec{
		histograms: make(map[string]*Histogram),
	}
}

// NewHistogram 创建直方图
func NewHistogram() *Histogram {
	return &Histogram{}
}

// NewGauge 创建仪表盘
func NewGauge() *Gauge {
	return &Gauge{}
}

// CounterVec 方法
func (cv *CounterVec) WithLabelValues(labels ...string) *Counter {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	key := strings.Join(labels, "|")
	if counter, exists := cv.counters[key]; exists {
		return counter
	}

	counter := NewCounter()
	cv.counters[key] = counter
	return counter
}

// HistogramVec 方法
func (hv *HistogramVec) WithLabelValues(labels ...string) *Histogram {
	hv.mu.Lock()
	defer hv.mu.Unlock()

	key := strings.Join(labels, "|")
	if histogram, exists := hv.histograms[key]; exists {
		return histogram
	}

	histogram := NewHistogram()
	hv.histograms[key] = histogram
	return histogram
}

// Counter 方法
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) Add(delta float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

func (c *Counter) Value() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value
}

// Histogram 方法
func (h *Histogram) Observe(value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sum += value
	h.count++
}

func (h *Histogram) Sum() float64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.sum
}

func (h *Histogram) Count() uint64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.count
}

// Gauge 方法
func (g *Gauge) Set(value float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value = value
}

func (g *Gauge) Inc() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value++
}

func (g *Gauge) Dec() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value--
}

func (g *Gauge) Add(delta float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value += delta
}

func (g *Gauge) Value() float64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.value
}

// Handler 获取HTTP处理器
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)

		// 简化的指标输出
		fmt.Fprintf(w, "# HELP stamina_active_users Number of active users\n")
		fmt.Fprintf(w, "stamina_active_users %.2f\n", m.ActiveUsers.Value())

		fmt.Fprintf(w, "# HELP stamina_redis_connections Number of Redis connections\n")
		fmt.Fprintf(w, "stamina_redis_connections %.2f\n", m.RedisConnections.Value())

		fmt.Fprintf(w, "# HELP stamina_cpu_usage_percent CPU usage percentage\n")
		fmt.Fprintf(w, "stamina_cpu_usage_percent %.2f\n", m.CPUUsage.Value())

		fmt.Fprintf(w, "# HELP stamina_memory_usage_bytes Memory usage in bytes\n")
		fmt.Fprintf(w, "stamina_memory_usage_bytes %.2f\n", m.MemoryUsage.Value())

		fmt.Fprintf(w, "# HELP stamina_goroutines Number of goroutines\n")
		fmt.Fprintf(w, "stamina_goroutines %.2f\n", m.GoroutineCount.Value())
	})
}

// RecordRequest 记录请求指标
func (m *Metrics) RecordRequest(method, endpoint string, duration time.Duration, status string) {
	m.RequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
	m.RequestCount.WithLabelValues(method, endpoint, status).Inc()
}

// RecordError 记录错误指标
func (m *Metrics) RecordError(errorType, operation string) {
	m.ErrorCount.WithLabelValues(errorType, operation).Inc()
}

// RecordStaminaConsumption 记录体力消耗
func (m *Metrics) RecordStaminaConsumption(reason string, amount float64) {
	m.StaminaConsumption.WithLabelValues(reason).Add(amount)
}

// RecordStaminaTransfer 记录体力转移
func (m *Metrics) RecordStaminaTransfer(transferType string, amount float64) {
	m.StaminaTransfer.WithLabelValues(transferType).Add(amount)
}

// SetActiveUsers 设置活跃用户数
func (m *Metrics) SetActiveUsers(count float64) {
	m.ActiveUsers.Set(count)
}

// SetRedisConnections 设置Redis连接数
func (m *Metrics) SetRedisConnections(count float64) {
	m.RedisConnections.Set(count)
}

// SetCPUUsage 设置CPU使用率
func (m *Metrics) SetCPUUsage(usage float64) {
	m.CPUUsage.Set(usage)
}

// SetMemoryUsage 设置内存使用量
func (m *Metrics) SetMemoryUsage(usage float64) {
	m.MemoryUsage.Set(usage)
}

// SetGoroutineCount 设置协程数量
func (m *Metrics) SetGoroutineCount(count float64) {
	m.GoroutineCount.Set(count)
}

// Timer 计时器
type Timer struct {
	start time.Time
}

// NewTimer 创建计时器
func NewTimer() *Timer {
	return &Timer{start: time.Now()}
}

// Duration 获取持续时间
func (t *Timer) Duration() time.Duration {
	return time.Since(t.start)
}
