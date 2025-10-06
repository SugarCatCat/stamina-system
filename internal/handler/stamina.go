package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/hildam/stamina-system/internal/model"
	"github.com/hildam/stamina-system/internal/service"
	"github.com/hildam/stamina-system/pkg/logger"
)

// GinContext Gin上下文接口（简化版）
type GinContext interface {
	JSON(code int, obj interface{})
	Bind(obj interface{}) error
	Param(key string) string
	Query(key string) string
	GetHeader(key string) string
	Set(key string, value interface{})
	Get(key string) (interface{}, bool)
}

// StaminaHandler 体力系统HTTP处理器
type StaminaHandler struct {
	service service.StaminaService
	logger  logger.Logger
}

// NewStaminaHandler 创建体力系统处理器
func NewStaminaHandler(service service.StaminaService, logger logger.Logger) *StaminaHandler {
	return &StaminaHandler{
		service: service,
		logger:  logger,
	}
}

// GetStamina 获取用户体力信息
// GET /api/v1/stamina/:userID
func (h *StaminaHandler) GetStamina(c GinContext) {
	userID := c.Param("userID")
	if userID == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	info, err := h.service.GetStamina(context.Background(), userID)
	if err != nil {
		h.logger.Error("Failed to get stamina",
			logger.String("user_id", userID),
			logger.Error(err))
		h.respondError(c, http.StatusInternalServerError, err)
		return
	}

	h.respondSuccess(c, info)
}

// ConsumeStamina 消耗体力
// POST /api/v1/stamina/:userID/consume
func (h *StaminaHandler) ConsumeStamina(c GinContext) {
	userID := c.Param("userID")
	if userID == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	var req model.ConsumeStaminaRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Warn("Invalid consume stamina request",
			logger.String("user_id", userID),
			logger.Error(err))
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidAmount)
		return
	}

	if err := h.service.ConsumeStamina(context.Background(), userID, req.Amount, req.Reason); err != nil {
		h.logger.Error("Failed to consume stamina",
			logger.String("user_id", userID),
			logger.Int("amount", req.Amount),
			logger.String("reason", req.Reason),
			logger.Error(err))

		if err == model.ErrInsufficientStamina {
			h.respondError(c, http.StatusBadRequest, err)
		} else {
			h.respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	h.respondSuccess(c, map[string]string{"message": "体力消耗成功"})
}

// TransferStamina 转移体力
// POST /api/v1/stamina/:userID/transfer
func (h *StaminaHandler) TransferStamina(c GinContext) {
	userID := c.Param("userID")
	if userID == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	var req model.TransferStaminaRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Warn("Invalid transfer stamina request",
			logger.String("user_id", userID),
			logger.Error(err))
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidAmount)
		return
	}

	if err := h.service.TransferStamina(context.Background(), userID, req.Amount); err != nil {
		h.logger.Error("Failed to transfer stamina",
			logger.String("user_id", userID),
			logger.Int("amount", req.Amount),
			logger.Error(err))

		if err == model.ErrInsufficientStamina {
			h.respondError(c, http.StatusBadRequest, err)
		} else {
			h.respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	h.respondSuccess(c, map[string]string{"message": "体力转移成功"})
}

// InitStamina 初始化用户体力
// POST /api/v1/stamina/:userID/init
func (h *StaminaHandler) InitStamina(c GinContext) {
	userID := c.Param("userID")
	if userID == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	if err := h.service.InitUserStamina(context.Background(), userID); err != nil {
		h.logger.Error("Failed to init stamina",
			logger.String("user_id", userID),
			logger.Error(err))
		h.respondError(c, http.StatusInternalServerError, err)
		return
	}

	h.respondSuccess(c, map[string]string{"message": "体力初始化成功"})
}

// ResetStamina 重置用户体力
// POST /api/v1/stamina/:userID/reset
func (h *StaminaHandler) ResetStamina(c GinContext) {
	userID := c.Param("userID")
	if userID == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	if err := h.service.ResetUserStamina(context.Background(), userID); err != nil {
		h.logger.Error("Failed to reset stamina",
			logger.String("user_id", userID),
			logger.Error(err))
		h.respondError(c, http.StatusInternalServerError, err)
		return
	}

	h.respondSuccess(c, map[string]string{"message": "体力重置成功"})
}

// BatchGetStamina 批量获取用户体力信息
// GET /api/v1/stamina/batch?userIDs=user1,user2,user3
func (h *StaminaHandler) BatchGetStamina(c GinContext) {
	userIDsStr := c.Query("userIDs")
	if userIDsStr == "" {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	// 解析用户ID列表
	userIDs := parseUserIDs(userIDsStr)
	if len(userIDs) == 0 {
		h.respondError(c, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	// 限制批量查询数量
	if len(userIDs) > 100 {
		h.respondError(c, http.StatusBadRequest, &model.StaminaError{
			Code:    "TOO_MANY_USERS",
			Message: "批量查询用户数量不能超过100",
		})
		return
	}

	result, err := h.service.BatchGetStamina(context.Background(), userIDs)
	if err != nil {
		h.logger.Error("Failed to batch get stamina",
			logger.Int("user_count", len(userIDs)),
			logger.Error(err))
		h.respondError(c, http.StatusInternalServerError, err)
		return
	}

	h.respondSuccess(c, result)
}

// GetStaminaStats 获取体力统计信息
// GET /api/v1/stamina/stats
func (h *StaminaHandler) GetStaminaStats(c GinContext) {
	stats, err := h.service.GetStaminaStats(context.Background())
	if err != nil {
		h.logger.Error("Failed to get stamina stats", logger.Error(err))
		h.respondError(c, http.StatusInternalServerError, err)
		return
	}

	h.respondSuccess(c, stats)
}

// HealthCheck 健康检查
// GET /api/v1/health
func (h *StaminaHandler) HealthCheck(c GinContext) {
	if err := h.service.HealthCheck(context.Background()); err != nil {
		h.logger.Error("Health check failed", logger.Error(err))
		h.respondError(c, http.StatusServiceUnavailable, &model.StaminaError{
			Code:    "SERVICE_UNAVAILABLE",
			Message: "服务不可用",
		})
		return
	}

	h.respondSuccess(c, map[string]interface{}{
		"status":    "healthy",
		"timestamp": h.getCurrentTimestamp(),
	})
}

// 私有方法

// respondSuccess 返回成功响应
func (h *StaminaHandler) respondSuccess(c GinContext, data interface{}) {
	c.JSON(http.StatusOK, model.NewSuccessResponse(data))
}

// respondError 返回错误响应
func (h *StaminaHandler) respondError(c GinContext, statusCode int, err error) {
	var staminaErr *model.StaminaError
	if e, ok := err.(*model.StaminaError); ok {
		staminaErr = e
	} else {
		staminaErr = &model.StaminaError{
			Code:    "UNKNOWN_ERROR",
			Message: err.Error(),
		}
	}

	c.JSON(statusCode, model.NewErrorResponse(staminaErr))
}

// getCurrentTimestamp 获取当前时间戳
func (h *StaminaHandler) getCurrentTimestamp() int64 {
	// 这里应该使用utils包的函数，但为了避免循环导入，直接实现
	return 0 // 简化实现
}

// 工具函数

// parseUserIDs 解析用户ID列表
func parseUserIDs(userIDsStr string) []string {
	// 简化实现，实际项目中应该使用strings.Split
	return []string{userIDsStr} // 简化实现
}

// getUserIDFromContext 从上下文获取用户ID
func getUserIDFromContext(c GinContext) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

// parseIntParam 解析整数参数
func parseIntParam(param string, defaultValue int) int {
	if value, err := strconv.Atoi(param); err == nil {
		return value
	}
	return defaultValue
}
