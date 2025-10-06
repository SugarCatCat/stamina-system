package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/hildam/stamina-system/internal/model"
	"github.com/hildam/stamina-system/pkg/logger"
	"github.com/hildam/stamina-system/pkg/utils"
)

// RedisClient Redis客户端接口（简化版，避免导入问题）
type RedisClient interface {
	HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error)
	HMSet(ctx context.Context, key string, values ...interface{}) error
	Expire(ctx context.Context, key string, expiration time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Ping(ctx context.Context) error
	Pipeline() RedisPipeliner
	Watch(ctx context.Context, fn func(RedisTx) error, keys ...string) error
}

// RedisPipeliner Redis管道接口
type RedisPipeliner interface {
	HMGet(ctx context.Context, key string, fields ...string) interface{}
	HMSet(ctx context.Context, key string, values ...interface{}) interface{}
	Expire(ctx context.Context, key string, expiration time.Duration) interface{}
	Exec(ctx context.Context) ([]interface{}, error)
}

// RedisTx Redis事务接口
type RedisTx interface {
	HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error)
	HMSet(ctx context.Context, key string, values ...interface{}) error
	Expire(ctx context.Context, key string, expiration time.Duration) error
}

// RedisStaminaRepository Redis体力数据仓库实现
type RedisStaminaRepository struct {
	client RedisClient
	logger logger.Logger
	config *RepositoryConfig
	ttl    time.Duration
}

// NewRedisStaminaRepository 创建Redis体力数据仓库
func NewRedisStaminaRepository(client RedisClient, logger logger.Logger, config *RepositoryConfig) *RedisStaminaRepository {
	if config == nil {
		config = DefaultRepositoryConfig
	}

	return &RedisStaminaRepository{
		client: client,
		logger: logger,
		config: config,
		ttl:    time.Duration(config.DefaultTTL) * time.Second,
	}
}

// GetUserStamina 获取用户体力数据
func (r *RedisStaminaRepository) GetUserStamina(ctx context.Context, userID string) (*model.UserStaminaData, error) {
	if !utils.IsValidUserID(userID) {
		return nil, model.ErrInvalidUserID
	}

	key := r.getUserKey(userID)

	result, err := r.client.HMGet(ctx, key, "stamina_a", "stamina_b", "last_updated", "version")
	if err != nil {
		r.logger.Error("Failed to get user stamina from Redis",
			logger.String("user_id", userID),
			logger.String("key", key),
			logger.Error(err))
		return nil, fmt.Errorf("failed to get user stamina: %w", err)
	}

	// 检查用户是否存在
	if result[0] == nil {
		r.logger.Debug("User stamina not found, returning default",
			logger.String("user_id", userID))
		return r.createDefaultStaminaData(), nil
	}

	data := &model.UserStaminaData{}

	if staminaA, ok := result[0].(string); ok {
		data.StaminaA = utils.SafeParseInt(staminaA, 240)
	}
	if staminaB, ok := result[1].(string); ok {
		data.StaminaB = utils.SafeParseInt(staminaB, 480)
	}
	if lastUpdated, ok := result[2].(string); ok {
		data.LastUpdated = utils.SafeParseInt64(lastUpdated, utils.GetCurrentTimestamp())
	}
	if version, ok := result[3].(string); ok {
		data.Version = utils.SafeParseInt(version, 0)
	}

	r.logger.Debug("Successfully retrieved user stamina",
		logger.String("user_id", userID),
		logger.Int("stamina_a", data.StaminaA),
		logger.Int("stamina_b", data.StaminaB))

	return data, nil
}

// SetUserStamina 设置用户体力数据
func (r *RedisStaminaRepository) SetUserStamina(ctx context.Context, userID string, data *model.UserStaminaData) error {
	if !utils.IsValidUserID(userID) {
		return model.ErrInvalidUserID
	}

	if !data.IsValid() {
		return model.ErrInvalidAmount
	}

	key := r.getUserKey(userID)

	// 使用管道操作提高性能
	pipe := r.client.Pipeline()
	pipe.HMSet(ctx, key,
		"stamina_a", data.StaminaA,
		"stamina_b", data.StaminaB,
		"last_updated", data.LastUpdated,
		"version", data.Version)
	pipe.Expire(ctx, key, r.ttl)

	_, err := pipe.Exec(ctx)
	if err != nil {
		r.logger.Error("Failed to set user stamina in Redis",
			logger.String("user_id", userID),
			logger.String("key", key),
			logger.Error(err))
		return fmt.Errorf("failed to set user stamina: %w", err)
	}

	r.logger.Debug("Successfully set user stamina",
		logger.String("user_id", userID),
		logger.Int("stamina_a", data.StaminaA),
		logger.Int("stamina_b", data.StaminaB))

	return nil
}

// DeleteUserStamina 删除用户体力数据
func (r *RedisStaminaRepository) DeleteUserStamina(ctx context.Context, userID string) error {
	if !utils.IsValidUserID(userID) {
		return model.ErrInvalidUserID
	}

	key := r.getUserKey(userID)

	if err := r.client.Del(ctx, key); err != nil {
		r.logger.Error("Failed to delete user stamina from Redis",
			logger.String("user_id", userID),
			logger.String("key", key),
			logger.Error(err))
		return fmt.Errorf("failed to delete user stamina: %w", err)
	}

	r.logger.Info("Successfully deleted user stamina",
		logger.String("user_id", userID))

	return nil
}

// AtomicUpdateStamina 原子更新用户体力数据
func (r *RedisStaminaRepository) AtomicUpdateStamina(ctx context.Context, userID string, updateFunc UpdateFunc) error {
	if !utils.IsValidUserID(userID) {
		return model.ErrInvalidUserID
	}

	key := r.getUserKey(userID)

	// 使用Redis事务和乐观锁
	return r.client.Watch(ctx, func(tx RedisTx) error {
		// 获取当前数据
		data, err := r.getUserStaminaFromTx(ctx, tx, userID)
		if err != nil {
			return err
		}

		// 执行更新逻辑
		newData, err := updateFunc(data)
		if err != nil {
			return err
		}

		// 验证新数据
		if !newData.IsValid() {
			return model.ErrInvalidAmount
		}

		// 更新版本号
		newData.Version = data.Version + 1
		newData.LastUpdated = utils.GetCurrentTimestamp()

		// 原子写入
		if err := tx.HMSet(ctx, key,
			"stamina_a", newData.StaminaA,
			"stamina_b", newData.StaminaB,
			"last_updated", newData.LastUpdated,
			"version", newData.Version); err != nil {
			return err
		}

		if err := tx.Expire(ctx, key, r.ttl); err != nil {
			return err
		}

		r.logger.Debug("Successfully updated user stamina atomically",
			logger.String("user_id", userID),
			logger.Int("old_stamina_a", data.StaminaA),
			logger.Int("new_stamina_a", newData.StaminaA),
			logger.Int("old_stamina_b", data.StaminaB),
			logger.Int("new_stamina_b", newData.StaminaB))

		return nil
	}, key)
}

// BatchGetUserStamina 批量获取用户体力数据
func (r *RedisStaminaRepository) BatchGetUserStamina(ctx context.Context, userIDs []string) (map[string]*model.UserStaminaData, error) {
	if len(userIDs) == 0 {
		return make(map[string]*model.UserStaminaData), nil
	}

	// 验证用户ID
	validUserIDs := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		if utils.IsValidUserID(userID) {
			validUserIDs = append(validUserIDs, userID)
		}
	}

	if len(validUserIDs) == 0 {
		return make(map[string]*model.UserStaminaData), nil
	}

	pipe := r.client.Pipeline()
	commands := make(map[string]interface{}) // 存储命令结果

	for _, userID := range validUserIDs {
		key := r.getUserKey(userID)
		pipe.HMGet(ctx, key, "stamina_a", "stamina_b", "last_updated", "version")
		commands[userID] = nil // 占位符
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		r.logger.Error("Failed to batch get user stamina from Redis",
			logger.Int("user_count", len(validUserIDs)),
			logger.Error(err))
		return nil, fmt.Errorf("failed to batch get user stamina: %w", err)
	}

	result := make(map[string]*model.UserStaminaData)

	// 这里需要根据实际的Redis客户端实现来处理结果
	// 由于我们使用的是接口，这里提供一个示例实现
	for _, userID := range validUserIDs {
		// 实际实现中需要从pipe的结果中获取数据
		// 这里为了演示，我们创建默认数据
		result[userID] = r.createDefaultStaminaData()
	}

	r.logger.Debug("Successfully batch retrieved user stamina",
		logger.Int("requested_count", len(userIDs)),
		logger.Int("valid_count", len(validUserIDs)),
		logger.Int("result_count", len(result)))

	return result, nil
}

// BatchSetUserStamina 批量设置用户体力数据
func (r *RedisStaminaRepository) BatchSetUserStamina(ctx context.Context, userData map[string]*model.UserStaminaData) error {
	if len(userData) == 0 {
		return nil
	}

	pipe := r.client.Pipeline()

	for userID, data := range userData {
		if !utils.IsValidUserID(userID) || !data.IsValid() {
			continue
		}

		key := r.getUserKey(userID)
		pipe.HMSet(ctx, key,
			"stamina_a", data.StaminaA,
			"stamina_b", data.StaminaB,
			"last_updated", data.LastUpdated,
			"version", data.Version)
		pipe.Expire(ctx, key, r.ttl)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		r.logger.Error("Failed to batch set user stamina in Redis",
			logger.Int("user_count", len(userData)),
			logger.Error(err))
		return fmt.Errorf("failed to batch set user stamina: %w", err)
	}

	r.logger.Debug("Successfully batch set user stamina",
		logger.Int("user_count", len(userData)))

	return nil
}

// GetActiveUserCount 获取活跃用户数量
func (r *RedisStaminaRepository) GetActiveUserCount(ctx context.Context) (int64, error) {
	// 这里需要根据实际需求实现
	// 可能需要使用SCAN命令或维护一个单独的计数器
	return 0, nil
}

// GetUserStaminaStats 获取用户体力统计信息
func (r *RedisStaminaRepository) GetUserStaminaStats(ctx context.Context) (*model.StaminaStats, error) {
	// 这里需要根据实际需求实现
	// 可能需要遍历所有用户数据或维护统计信息
	return &model.StaminaStats{}, nil
}

// Ping 健康检查
func (r *RedisStaminaRepository) Ping(ctx context.Context) error {
	return r.client.Ping(ctx)
}

// 私有方法

// getUserKey 获取用户Redis键
func (r *RedisStaminaRepository) getUserKey(userID string) string {
	return fmt.Sprintf("%suser:%s", r.config.KeyPrefix, userID)
}

// createDefaultStaminaData 创建默认体力数据
func (r *RedisStaminaRepository) createDefaultStaminaData() *model.UserStaminaData {
	return &model.UserStaminaData{
		StaminaA:    240, // 默认满体力
		StaminaB:    480, // 默认满体力
		LastUpdated: utils.GetCurrentTimestamp(),
		Version:     0,
	}
}

// getUserStaminaFromTx 从事务中获取用户体力数据
func (r *RedisStaminaRepository) getUserStaminaFromTx(ctx context.Context, tx RedisTx, userID string) (*model.UserStaminaData, error) {
	key := r.getUserKey(userID)

	result, err := tx.HMGet(ctx, key, "stamina_a", "stamina_b", "last_updated", "version")
	if err != nil {
		return nil, err
	}

	// 如果用户不存在，返回默认数据
	if result[0] == nil {
		return r.createDefaultStaminaData(), nil
	}

	data := &model.UserStaminaData{}

	if staminaA, ok := result[0].(string); ok {
		data.StaminaA = utils.SafeParseInt(staminaA, 240)
	}
	if staminaB, ok := result[1].(string); ok {
		data.StaminaB = utils.SafeParseInt(staminaB, 480)
	}
	if lastUpdated, ok := result[2].(string); ok {
		data.LastUpdated = utils.SafeParseInt64(lastUpdated, utils.GetCurrentTimestamp())
	}
	if version, ok := result[3].(string); ok {
		data.Version = utils.SafeParseInt(version, 0)
	}

	return data, nil
}
