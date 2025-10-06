package service

import (
	"context"

	"github.com/hildam/stamina-system/internal/model"
)

// StaminaService 体力系统业务逻辑接口
type StaminaService interface {
	// 核心功能
	GetStamina(ctx context.Context, userID string) (*model.StaminaInfo, error)
	ConsumeStamina(ctx context.Context, userID string, amount int, reason string) error
	TransferStamina(ctx context.Context, userID string, amount int) error

	// 管理功能
	InitUserStamina(ctx context.Context, userID string) error
	ResetUserStamina(ctx context.Context, userID string) error

	// 批量操作
	BatchGetStamina(ctx context.Context, userIDs []string) (map[string]*model.StaminaInfo, error)

	// 统计功能
	GetStaminaStats(ctx context.Context) (*model.StaminaStats, error)

	// 健康检查
	HealthCheck(ctx context.Context) error
}

// EventPublisher 事件发布接口
type EventPublisher interface {
	PublishStaminaChanged(ctx context.Context, event *model.StaminaChangedEvent) error
}

// ServiceConfig 服务配置
type ServiceConfig struct {
	MaxStaminaA int // 主体力条上限
	MaxStaminaB int // 备用体力条上限
	RegenRate   int // 恢复速率(秒/点)
}
