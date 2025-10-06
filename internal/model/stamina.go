package model

import (
	"encoding/json"
	"time"
)

// UserStaminaData 用户体力数据 - Redis存储格式
type UserStaminaData struct {
	StaminaA    int   `json:"stamina_a" redis:"stamina_a"`       // 主体力条当前值
	StaminaB    int   `json:"stamina_b" redis:"stamina_b"`       // 备用体力条当前值
	LastUpdated int64 `json:"last_updated" redis:"last_updated"` // 最后更新时间戳(秒)
	Version     int   `json:"version" redis:"version"`           // 数据版本号(乐观锁)
}

// StaminaInfo 体力信息 - API响应格式
type StaminaInfo struct {
	StaminaA    int   `json:"stamina_a"`     // 主体力条当前值
	StaminaB    int   `json:"stamina_b"`     // 备用体力条当前值
	MaxStaminaA int   `json:"max_stamina_a"` // 主体力条上限
	MaxStaminaB int   `json:"max_stamina_b"` // 备用体力条上限
	NextRegenAt int64 `json:"next_regen_at"` // 下次恢复时间戳
	IsFrozen    bool  `json:"is_frozen"`     // 是否冻结恢复
	LastUpdated int64 `json:"last_updated"`  // 最后更新时间戳
}

// ConsumeStaminaRequest 体力消耗请求
type ConsumeStaminaRequest struct {
	Amount int    `json:"amount" binding:"required,min=1"` // 消耗数量
	Reason string `json:"reason" binding:"required"`       // 消耗原因
}

// TransferStaminaRequest 体力转移请求
type TransferStaminaRequest struct {
	Amount int `json:"amount" binding:"required,min=1"` // 转移数量
}

// StaminaChangedEvent 体力变化事件
type StaminaChangedEvent struct {
	UserID      string    `json:"user_id"`       // 用户ID
	EventType   EventType `json:"event_type"`    // 事件类型
	OldStaminaA int       `json:"old_stamina_a"` // 变化前主体力
	NewStaminaA int       `json:"new_stamina_a"` // 变化后主体力
	OldStaminaB int       `json:"old_stamina_b"` // 变化前备用体力
	NewStaminaB int       `json:"new_stamina_b"` // 变化后备用体力
	Amount      int       `json:"amount"`        // 变化数量
	Reason      string    `json:"reason,omitempty"` // 变化原因
	Timestamp   int64     `json:"timestamp"`     // 事件时间戳
}

// EventType 事件类型
type EventType string

const (
	EventTypeConsume  EventType = "consume"  // 消耗体力
	EventTypeTransfer EventType = "transfer" // 转移体力
	EventTypeRegen    EventType = "regen"    // 恢复体力
	EventTypeInit     EventType = "init"     // 初始化体力
)

// StaminaError 体力系统错误
type StaminaError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *StaminaError) Error() string {
	return e.Message
}

// 预定义错误
var (
	ErrUserNotFound        = &StaminaError{Code: "USER_NOT_FOUND", Message: "用户不存在"}
	ErrInsufficientStamina = &StaminaError{Code: "INSUFFICIENT_STAMINA", Message: "体力不足"}
	ErrInvalidAmount       = &StaminaError{Code: "INVALID_AMOUNT", Message: "无效的数量"}
	ErrStaminaFrozen       = &StaminaError{Code: "STAMINA_FROZEN", Message: "体力恢复已冻结"}
	ErrConcurrentUpdate    = &StaminaError{Code: "CONCURRENT_UPDATE", Message: "并发更新冲突"}
	ErrInvalidUserID       = &StaminaError{Code: "INVALID_USER_ID", Message: "无效的用户ID"}
	ErrSystemError         = &StaminaError{Code: "SYSTEM_ERROR", Message: "系统错误"}
)

// APIResponse 通用API响应格式
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError API错误格式
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// StaminaStats 体力统计信息
type StaminaStats struct {
	TotalUsers    int64   `json:"total_users"`     // 总用户数
	AvgStaminaA   float64 `json:"avg_stamina_a"`   // 平均主体力
	AvgStaminaB   float64 `json:"avg_stamina_b"`   // 平均备用体力
	TotalStaminaA int64   `json:"total_stamina_a"` // 总主体力
	TotalStaminaB int64   `json:"total_stamina_b"` // 总备用体力
}

// UserStaminaData 方法

// IsValid 验证数据有效性
func (d *UserStaminaData) IsValid() bool {
	return d.StaminaA >= 0 && d.StaminaB >= 0 && d.LastUpdated > 0
}

// Clone 克隆数据
func (d *UserStaminaData) Clone() *UserStaminaData {
	return &UserStaminaData{
		StaminaA:    d.StaminaA,
		StaminaB:    d.StaminaB,
		LastUpdated: d.LastUpdated,
		Version:     d.Version,
	}
}

// GetTotalStamina 获取总体力
func (d *UserStaminaData) GetTotalStamina() int {
	return d.StaminaA + d.StaminaB
}

// StaminaChangedEvent 方法

// ToJSON 转换为JSON
func (e *StaminaChangedEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// NewStaminaChangedEvent 创建体力变化事件
func NewStaminaChangedEvent(userID string, eventType EventType, oldA, newA, oldB, newB, amount int, reason string) *StaminaChangedEvent {
	return &StaminaChangedEvent{
		UserID:      userID,
		EventType:   eventType,
		OldStaminaA: oldA,
		NewStaminaA: newA,
		OldStaminaB: oldB,
		NewStaminaB: newB,
		Amount:      amount,
		Reason:      reason,
		Timestamp:   time.Now().Unix(),
	}
}

// StaminaInfo 方法

// GetTotalStamina 获取总体力
func (s *StaminaInfo) GetTotalStamina() int {
	return s.StaminaA + s.StaminaB
}

// GetMaxTotalStamina 获取总体力上限
func (s *StaminaInfo) GetMaxTotalStamina() int {
	return s.MaxStaminaA + s.MaxStaminaB
}

// IsFullyRecovered 检查是否完全恢复
func (s *StaminaInfo) IsFullyRecovered() bool {
	return s.StaminaA == s.MaxStaminaA && s.StaminaB == s.MaxStaminaB
}

// CanConsume 检查是否可以消耗指定数量的体力
func (s *StaminaInfo) CanConsume(amount int) bool {
	return s.GetTotalStamina() >= amount
}

// 工具函数

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    data,
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(err *StaminaError) *APIResponse {
	return &APIResponse{
		Success: false,
		Error: &APIError{
			Code:    err.Code,
			Message: err.Message,
		},
	}
}

// IsValidUserID 验证用户ID格式
func IsValidUserID(userID string) bool {
	return len(userID) > 0 && len(userID) <= 64
}

// IsValidAmount 验证数量有效性
func IsValidAmount(amount int) bool {
	return amount > 0 && amount <= 10000 // 设置合理的上限
}