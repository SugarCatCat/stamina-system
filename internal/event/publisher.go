package event

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hildam/stamina-system/internal/model"
	"github.com/hildam/stamina-system/pkg/logger"
)

// Publisher 事件发布器接口
type Publisher interface {
	PublishStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error
	Close() error
}

// EventHandler 事件处理器接口
type EventHandler interface {
	HandleStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error
}

// AsyncPublisher 异步事件发布器
type AsyncPublisher struct {
	handlers []EventHandler
	logger   logger.Logger
	eventCh  chan *model.StaminaChangedEvent
	done     chan struct{}
}

// NewAsyncPublisher 创建异步事件发布器
func NewAsyncPublisher(logger logger.Logger, bufferSize int) *AsyncPublisher {
	p := &AsyncPublisher{
		handlers: make([]EventHandler, 0),
		logger:   logger,
		eventCh:  make(chan *model.StaminaChangedEvent, bufferSize),
		done:     make(chan struct{}),
	}
	
	// 启动事件处理协程
	go p.processEvents()
	
	return p
}

// AddHandler 添加事件处理器
func (p *AsyncPublisher) AddHandler(handler EventHandler) {
	p.handlers = append(p.handlers, handler)
}

// PublishStaminaChanged 发布体力变化事件
func (p *AsyncPublisher) PublishStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error {
	select {
	case p.eventCh <- event:
		p.logger.Debug("Event published successfully",
			logger.String("user_id", event.UserID),
			logger.String("event_type", string(event.EventType)),
			logger.Int("amount", event.Amount))
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		// 如果缓冲区满了，记录警告但不阻塞
		p.logger.Warn("Event buffer is full, dropping event",
			logger.String("user_id", event.UserID),
			logger.String("event_type", string(event.EventType)))
		return fmt.Errorf("event buffer is full")
	}
}

// Close 关闭发布器
func (p *AsyncPublisher) Close() error {
	close(p.done)
	close(p.eventCh)
	return nil
}

// processEvents 处理事件
func (p *AsyncPublisher) processEvents() {
	for {
		select {
		case event := <-p.eventCh:
			if event != nil {
				p.handleEvent(context.Background(), event)
			}
		case <-p.done:
			// 处理剩余事件
			for event := range p.eventCh {
				p.handleEvent(context.Background(), event)
			}
			return
		}
	}
}

// handleEvent 处理单个事件
func (p *AsyncPublisher) handleEvent(ctx context.Context, event *model.StaminaChangedEvent) {
	for _, handler := range p.handlers {
		if err := handler.HandleStaminaChanged(ctx, event); err != nil {
			p.logger.Error("Failed to handle stamina changed event",
				logger.String("user_id", event.UserID),
				logger.String("event_type", string(event.EventType)),
				logger.Error(err))
		}
	}
}

// LoggingEventHandler 日志事件处理器
type LoggingEventHandler struct {
	logger logger.Logger
}

// NewLoggingEventHandler 创建日志事件处理器
func NewLoggingEventHandler(logger logger.Logger) *LoggingEventHandler {
	return &LoggingEventHandler{logger: logger}
}

// HandleStaminaChanged 处理体力变化事件
func (h *LoggingEventHandler) HandleStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error {
	eventJSON, _ := json.Marshal(event)
	
	h.logger.Info("Stamina changed event",
		logger.String("user_id", event.UserID),
		logger.String("event_type", string(event.EventType)),
		logger.Int("old_stamina_a", event.OldStaminaA),
		logger.Int("new_stamina_a", event.NewStaminaA),
		logger.Int("old_stamina_b", event.OldStaminaB),
		logger.Int("new_stamina_b", event.NewStaminaB),
		logger.Int("amount", event.Amount),
		logger.String("reason", event.Reason),
		logger.String("event_json", string(eventJSON)))
	
	return nil
}

// MetricsEventHandler 监控指标事件处理器
type MetricsEventHandler struct {
	// 这里可以添加监控指标收集逻辑
	logger logger.Logger
}

// NewMetricsEventHandler 创建监控指标事件处理器
func NewMetricsEventHandler(logger logger.Logger) *MetricsEventHandler {
	return &MetricsEventHandler{logger: logger}
}

// HandleStaminaChanged 处理体力变化事件
func (h *MetricsEventHandler) HandleStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error {
	// 这里可以添加监控指标更新逻辑
	// 例如：更新用户活跃度、体力消耗统计等
	
	h.logger.Debug("Processing metrics for stamina event",
		logger.String("user_id", event.UserID),
		logger.String("event_type", string(event.EventType)))
	
	return nil
}

// SyncPublisher 同步事件发布器（用于测试或简单场景）
type SyncPublisher struct {
	handlers []EventHandler
	logger   logger.Logger
}

// NewSyncPublisher 创建同步事件发布器
func NewSyncPublisher(logger logger.Logger) *SyncPublisher {
	return &SyncPublisher{
		handlers: make([]EventHandler, 0),
		logger:   logger,
	}
}

// AddHandler 添加事件处理器
func (p *SyncPublisher) AddHandler(handler EventHandler) {
	p.handlers = append(p.handlers, handler)
}

// PublishStaminaChanged 发布体力变化事件
func (p *SyncPublisher) PublishStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error {
	for _, handler := range p.handlers {
		if err := handler.HandleStaminaChanged(ctx, event); err != nil {
			p.logger.Error("Failed to handle stamina changed event",
				logger.String("user_id", event.UserID),
				logger.String("event_type", string(event.EventType)),
				logger.Error(err))
			return err
		}
	}
	return nil
}

// Close 关闭发布器
func (p *SyncPublisher) Close() error {
	return nil
}

// NoOpPublisher 空操作发布器（用于禁用事件发布）
type NoOpPublisher struct{}

// NewNoOpPublisher 创建空操作发布器
func NewNoOpPublisher() *NoOpPublisher {
	return &NoOpPublisher{}
}

// PublishStaminaChanged 发布体力变化事件（空操作）
func (p *NoOpPublisher) PublishStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error {
	return nil
}

// Close 关闭发布器
func (p *NoOpPublisher) Close() error {
	return nil
}