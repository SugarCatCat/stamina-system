package service

import (
	"context"
	"fmt"

	"github.com/hildam/stamina-system/internal/config"
	"github.com/hildam/stamina-system/internal/model"
	"github.com/hildam/stamina-system/internal/repository"
	"github.com/hildam/stamina-system/pkg/logger"
	"github.com/hildam/stamina-system/pkg/metrics"
	"github.com/hildam/stamina-system/pkg/utils"
)

// StaminaServiceImpl 体力系统业务逻辑实现
type StaminaServiceImpl struct {
	repo      repository.StaminaRepository
	publisher EventPublisher
	config    *config.StaminaConfig
	logger    logger.Logger
	metrics   *metrics.Metrics
}

// NewStaminaService 创建体力系统服务
func NewStaminaService(
	repo repository.StaminaRepository,
	publisher EventPublisher,
	config *config.StaminaConfig,
	logger logger.Logger,
	metrics *metrics.Metrics,
) *StaminaServiceImpl {
	return &StaminaServiceImpl{
		repo:      repo,
		publisher: publisher,
		config:    config,
		logger:    logger,
		metrics:   metrics,
	}
}

// GetStamina 获取用户体力信息
func (s *StaminaServiceImpl) GetStamina(ctx context.Context, userID string) (*model.StaminaInfo, error) {
	timer := metrics.NewTimer()
	defer func() {
		s.metrics.RecordRequest("GET", "/stamina", timer.Duration(), "200")
	}()

	if !model.IsValidUserID(userID) {
		s.metrics.RecordError("invalid_user_id", "get_stamina")
		return nil, model.ErrInvalidUserID
	}

	// 获取用户数据
	data, err := s.repo.GetUserStamina(ctx, userID)
	if err != nil {
		s.metrics.RecordError("repo_error", "get_stamina")
		s.logger.Error("Failed to get user stamina from repository",
			logger.String("user_id", userID),
			logger.Error(err))
		return nil, fmt.Errorf("failed to get user stamina: %w", err)
	}

	// 计算当前体力
	info := s.calculateCurrentStamina(data)

	// 如果体力发生了变化，更新存储
	if info.StaminaA != data.StaminaA || info.StaminaB != data.StaminaB {
		newData := &model.UserStaminaData{
			StaminaA:    info.StaminaA,
			StaminaB:    info.StaminaB,
			LastUpdated: utils.GetCurrentTimestamp(),
			Version:     data.Version,
		}

		if err := s.repo.SetUserStamina(ctx, userID, newData); err != nil {
			s.logger.Warn("Failed to update stamina after regeneration",
				logger.String("user_id", userID),
				logger.Error(err))
		} else {
			// 发布体力恢复事件
			if s.publisher != nil {
				event := model.NewStaminaChangedEvent(
					userID, model.EventTypeRegen,
					data.StaminaA, info.StaminaA,
					data.StaminaB, info.StaminaB,
					(info.StaminaA-data.StaminaA)+(info.StaminaB-data.StaminaB),
					"auto_regen")
				s.publisher.PublishStaminaChanged(ctx, event)
			}
		}
	}

	s.logger.Debug("Successfully retrieved user stamina",
		logger.String("user_id", userID),
		logger.Int("stamina_a", info.StaminaA),
		logger.Int("stamina_b", info.StaminaB),
		logger.Bool("is_frozen", info.IsFrozen))

	return info, nil
}

// ConsumeStamina 消耗体力
func (s *StaminaServiceImpl) ConsumeStamina(ctx context.Context, userID string, amount int, reason string) error {
	timer := metrics.NewTimer()
	defer func() {
		s.metrics.RecordRequest("POST", "/stamina/consume", timer.Duration(), "200")
	}()

	if !model.IsValidUserID(userID) {
		s.metrics.RecordError("invalid_user_id", "consume_stamina")
		return model.ErrInvalidUserID
	}

	if !model.IsValidAmount(amount) {
		s.metrics.RecordError("invalid_amount", "consume_stamina")
		return model.ErrInvalidAmount
	}

	// 原子更新体力数据
	err := s.repo.AtomicUpdateStamina(ctx, userID, func(data *model.UserStaminaData) (*model.UserStaminaData, error) {
		// 计算当前体力
		currentInfo := s.calculateCurrentStamina(data)

		// 检查体力是否足够
		totalStamina := currentInfo.StaminaA + currentInfo.StaminaB
		if totalStamina < amount {
			return nil, model.ErrInsufficientStamina
		}

		// 执行消耗逻辑
		newData := data.Clone()
		newData.StaminaA = currentInfo.StaminaA
		newData.StaminaB = currentInfo.StaminaB

		remaining := amount

		// 优先消耗主体力条
		if newData.StaminaA > 0 {
			consumeFromA := utils.Min(remaining, newData.StaminaA)
			newData.StaminaA -= consumeFromA
			remaining -= consumeFromA
		}

		// 消耗备用体力条
		if remaining > 0 && newData.StaminaB > 0 {
			consumeFromB := utils.Min(remaining, newData.StaminaB)
			newData.StaminaB -= consumeFromB
			remaining -= consumeFromB
		}

		// 发布体力消耗事件
		if s.publisher != nil {
			event := model.NewStaminaChangedEvent(
				userID, model.EventTypeConsume,
				currentInfo.StaminaA, newData.StaminaA,
				currentInfo.StaminaB, newData.StaminaB,
				amount, reason)
			s.publisher.PublishStaminaChanged(ctx, event)
		}

		// 记录消耗指标
		s.metrics.RecordStaminaConsumption(reason, float64(amount))

		s.logger.Info("Successfully consumed stamina",
			logger.String("user_id", userID),
			logger.Int("amount", amount),
			logger.String("reason", reason),
			logger.Int("old_stamina_a", currentInfo.StaminaA),
			logger.Int("new_stamina_a", newData.StaminaA),
			logger.Int("old_stamina_b", currentInfo.StaminaB),
			logger.Int("new_stamina_b", newData.StaminaB))

		return newData, nil
	})

	if err != nil {
		s.metrics.RecordError("consume_failed", "consume_stamina")
		s.logger.Error("Failed to consume stamina",
			logger.String("user_id", userID),
			logger.Int("amount", amount),
			logger.String("reason", reason),
			logger.Error(err))
		return err
	}

	return nil
}

// TransferStamina 转移体力（从备用体力条转移到主体力条）
func (s *StaminaServiceImpl) TransferStamina(ctx context.Context, userID string, amount int) error {
	timer := metrics.NewTimer()
	defer func() {
		s.metrics.RecordRequest("POST", "/stamina/transfer", timer.Duration(), "200")
	}()

	if !model.IsValidUserID(userID) {
		s.metrics.RecordError("invalid_user_id", "transfer_stamina")
		return model.ErrInvalidUserID
	}

	if !model.IsValidAmount(amount) {
		s.metrics.RecordError("invalid_amount", "transfer_stamina")
		return model.ErrInvalidAmount
	}

	// 原子更新体力数据
	err := s.repo.AtomicUpdateStamina(ctx, userID, func(data *model.UserStaminaData) (*model.UserStaminaData, error) {
		// 计算当前体力
		currentInfo := s.calculateCurrentStamina(data)

		// 检查备用体力是否足够
		if currentInfo.StaminaB < amount {
			return nil, model.ErrInsufficientStamina
		}

		// 检查主体力条是否已满
		if currentInfo.StaminaA >= s.config.MaxStaminaA {
			return nil, fmt.Errorf("主体力条已满，无法转移")
		}

		// 执行转移逻辑
		newData := data.Clone()
		newData.StaminaA = currentInfo.StaminaA
		newData.StaminaB = currentInfo.StaminaB

		// 计算实际可转移的数量
		maxTransfer := s.config.MaxStaminaA - newData.StaminaA
		actualTransfer := utils.Min(amount, maxTransfer)
		actualTransfer = utils.Min(actualTransfer, newData.StaminaB)

		// 执行转移
		newData.StaminaA += actualTransfer
		newData.StaminaB -= actualTransfer

		// 发布体力转移事件
		if s.publisher != nil {
			event := model.NewStaminaChangedEvent(
				userID, model.EventTypeTransfer,
				currentInfo.StaminaA, newData.StaminaA,
				currentInfo.StaminaB, newData.StaminaB,
				actualTransfer, "manual_transfer")
			s.publisher.PublishStaminaChanged(ctx, event)
		}

		// 记录转移指标
		s.metrics.RecordStaminaTransfer("manual", float64(actualTransfer))

		s.logger.Info("Successfully transferred stamina",
			logger.String("user_id", userID),
			logger.Int("requested_amount", amount),
			logger.Int("actual_amount", actualTransfer),
			logger.Int("old_stamina_a", currentInfo.StaminaA),
			logger.Int("new_stamina_a", newData.StaminaA),
			logger.Int("old_stamina_b", currentInfo.StaminaB),
			logger.Int("new_stamina_b", newData.StaminaB))

		return newData, nil
	})

	if err != nil {
		s.metrics.RecordError("transfer_failed", "transfer_stamina")
		s.logger.Error("Failed to transfer stamina",
			logger.String("user_id", userID),
			logger.Int("amount", amount),
			logger.Error(err))
		return err
	}

	return nil
}

// InitUserStamina 初始化用户体力
func (s *StaminaServiceImpl) InitUserStamina(ctx context.Context, userID string) error {
	if !model.IsValidUserID(userID) {
		return model.ErrInvalidUserID
	}

	data := &model.UserStaminaData{
		StaminaA:    s.config.MaxStaminaA,
		StaminaB:    s.config.MaxStaminaB,
		LastUpdated: utils.GetCurrentTimestamp(),
		Version:     0,
	}

	if err := s.repo.SetUserStamina(ctx, userID, data); err != nil {
		s.logger.Error("Failed to initialize user stamina",
			logger.String("user_id", userID),
			logger.Error(err))
		return err
	}

	// 发布初始化事件
	if s.publisher != nil {
		event := model.NewStaminaChangedEvent(
			userID, model.EventTypeInit,
			0, data.StaminaA,
			0, data.StaminaB,
			data.StaminaA+data.StaminaB, "init")
		s.publisher.PublishStaminaChanged(ctx, event)
	}

	s.logger.Info("Successfully initialized user stamina",
		logger.String("user_id", userID))

	return nil
}

// ResetUserStamina 重置用户体力
func (s *StaminaServiceImpl) ResetUserStamina(ctx context.Context, userID string) error {
	if !model.IsValidUserID(userID) {
		return model.ErrInvalidUserID
	}

	// 获取当前数据用于事件发布
	oldData, err := s.repo.GetUserStamina(ctx, userID)
	if err != nil {
		return err
	}

	data := &model.UserStaminaData{
		StaminaA:    s.config.MaxStaminaA,
		StaminaB:    s.config.MaxStaminaB,
		LastUpdated: utils.GetCurrentTimestamp(),
		Version:     oldData.Version + 1,
	}

	if err := s.repo.SetUserStamina(ctx, userID, data); err != nil {
		s.logger.Error("Failed to reset user stamina",
			logger.String("user_id", userID),
			logger.Error(err))
		return err
	}

	// 发布重置事件
	if s.publisher != nil {
		event := model.NewStaminaChangedEvent(
			userID, model.EventTypeInit,
			oldData.StaminaA, data.StaminaA,
			oldData.StaminaB, data.StaminaB,
			(data.StaminaA-oldData.StaminaA)+(data.StaminaB-oldData.StaminaB),
			"reset")
		s.publisher.PublishStaminaChanged(ctx, event)
	}

	s.logger.Info("Successfully reset user stamina",
		logger.String("user_id", userID))

	return nil
}

// BatchGetStamina 批量获取用户体力信息
func (s *StaminaServiceImpl) BatchGetStamina(ctx context.Context, userIDs []string) (map[string]*model.StaminaInfo, error) {
	if len(userIDs) == 0 {
		return make(map[string]*model.StaminaInfo), nil
	}

	// 批量获取数据
	dataMap, err := s.repo.BatchGetUserStamina(ctx, userIDs)
	if err != nil {
		s.logger.Error("Failed to batch get user stamina",
			logger.Int("user_count", len(userIDs)),
			logger.Error(err))
		return nil, err
	}

	// 计算当前体力
	result := make(map[string]*model.StaminaInfo)
	for userID, data := range dataMap {
		if data != nil {
			result[userID] = s.calculateCurrentStamina(data)
		}
	}

	s.logger.Debug("Successfully batch retrieved user stamina",
		logger.Int("requested_count", len(userIDs)),
		logger.Int("result_count", len(result)))

	return result, nil
}

// GetStaminaStats 获取体力统计信息
func (s *StaminaServiceImpl) GetStaminaStats(ctx context.Context) (*model.StaminaStats, error) {
	return s.repo.GetUserStaminaStats(ctx)
}

// HealthCheck 健康检查
func (s *StaminaServiceImpl) HealthCheck(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// calculateCurrentStamina 计算当前体力（核心算法）
func (s *StaminaServiceImpl) calculateCurrentStamina(data *model.UserStaminaData) *model.StaminaInfo {
	currentTime := utils.GetCurrentTimestamp()
	elapsedSeconds := currentTime - data.LastUpdated

	// 计算可恢复的点数
	regenRateSeconds := int64(s.config.RegenRate.Seconds())
	potentialRegenPoints := int(elapsedSeconds / regenRateSeconds)

	currentA := data.StaminaA
	currentB := data.StaminaB

	// 检查溢出冻结状态
	isFrozen := currentA > s.config.MaxStaminaA
	if isFrozen {
		// 冻结状态，不恢复体力
		return &model.StaminaInfo{
			StaminaA:    currentA,
			StaminaB:    currentB,
			MaxStaminaA: s.config.MaxStaminaA,
			MaxStaminaB: s.config.MaxStaminaB,
			NextRegenAt: 0, // 冻结状态下无恢复时间
			IsFrozen:    true,
			LastUpdated: currentTime,
		}
	}

	// 恢复主体力条
	if currentA < s.config.MaxStaminaA && potentialRegenPoints > 0 {
		neededForA := s.config.MaxStaminaA - currentA
		regenForA := utils.Min(potentialRegenPoints, neededForA)
		currentA += regenForA
		potentialRegenPoints -= regenForA
	}

	// 恢复备用体力条
	if currentB < s.config.MaxStaminaB && potentialRegenPoints > 0 {
		neededForB := s.config.MaxStaminaB - currentB
		regenForB := utils.Min(potentialRegenPoints, neededForB)
		currentB += regenForB
	}

	// 计算下次恢复时间
	var nextRegenAt int64
	if currentA < s.config.MaxStaminaA || currentB < s.config.MaxStaminaB {
		nextRegenAt = currentTime + regenRateSeconds
	}

	return &model.StaminaInfo{
		StaminaA:    currentA,
		StaminaB:    currentB,
		MaxStaminaA: s.config.MaxStaminaA,
		MaxStaminaB: s.config.MaxStaminaB,
		NextRegenAt: nextRegenAt,
		IsFrozen:    false,
		LastUpdated: currentTime,
	}
}
