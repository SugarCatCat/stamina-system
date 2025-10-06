package repository

import (
	"context"

	"github.com/hildam/stamina-system/internal/model"
)

// StaminaRepository 体力数据访问接口
type StaminaRepository interface {
	// 基础操作
	GetUserStamina(ctx context.Context, userID string) (*model.UserStaminaData, error)
	SetUserStamina(ctx context.Context, userID string, data *model.UserStaminaData) error
	DeleteUserStamina(ctx context.Context, userID string) error

	// 原子操作
	AtomicUpdateStamina(ctx context.Context, userID string, updateFunc UpdateFunc) error

	// 批量操作
	BatchGetUserStamina(ctx context.Context, userIDs []string) (map[string]*model.UserStaminaData, error)
	BatchSetUserStamina(ctx context.Context, userData map[string]*model.UserStaminaData) error

	// 统计操作
	GetActiveUserCount(ctx context.Context) (int64, error)
	GetUserStaminaStats(ctx context.Context) (*model.StaminaStats, error)

	// 健康检查
	Ping(ctx context.Context) error
}

// UpdateFunc 更新函数类型
type UpdateFunc func(*model.UserStaminaData) (*model.UserStaminaData, error)

// RepositoryConfig 仓库配置
type RepositoryConfig struct {
	KeyPrefix  string // Redis键前缀
	DefaultTTL int64  // 默认过期时间(秒)
}

// DefaultRepositoryConfig 默认仓库配置
var DefaultRepositoryConfig = &RepositoryConfig{
	KeyPrefix:  "stamina:",
	DefaultTTL: 86400, // 24小时
}
