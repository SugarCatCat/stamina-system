package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/hildam/stamina-system/pkg/logger"
	"github.com/hildam/stamina-system/pkg/metrics"
)

// GinContext Gin上下文接口（简化版，避免导入问题）
type GinContext interface {
	Next()
	Abort()
	AbortWithStatusJSON(code int, jsonObj interface{})
	GetHeader(key string) string
	Set(key string, value interface{})
	Get(key string) (interface{}, bool)
	Request() *http.Request
	Writer() http.ResponseWriter
}

// LoggingMiddleware 日志中间件
func LoggingMiddleware(log logger.Logger) func(GinContext) {
	return func(c GinContext) {
		start := time.Now()
		path := c.Request().URL.Path
		method := c.Request().Method

		// 处理请求
		c.Next()

		// 记录日志
		duration := time.Since(start)
		log.Info("HTTP Request",
			logger.String("method", method),
			logger.String("path", path),
			logger.Duration("duration", duration),
			logger.String("user_agent", c.GetHeader("User-Agent")),
			logger.String("remote_addr", c.Request().RemoteAddr))
	}
}

// MetricsMiddleware 监控中间件
func MetricsMiddleware(metrics *metrics.Metrics) func(GinContext) {
	return func(c GinContext) {
		start := time.Now()
		path := c.Request().URL.Path
		method := c.Request().Method

		// 处理请求
		c.Next()

		// 记录指标
		duration := time.Since(start)
		status := "200" // 默认状态码，实际应该从响应中获取

		metrics.RecordRequest(method, path, duration, status)
	}
}

// CORSMiddleware CORS中间件
func CORSMiddleware() func(GinContext) {
	return func(c GinContext) {
		writer := c.Writer()
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Credentials", "true")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request().Method == "OPTIONS" {
			c.AbortWithStatusJSON(http.StatusNoContent, nil)
			return
		}

		c.Next()
	}
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(logger logger.Logger) func(GinContext) {
	return func(c GinContext) {
		// 这里可以实现基于IP或用户的限流逻辑
		// 简化实现，实际项目中可以使用Redis实现分布式限流

		c.Next()
	}
}

// ErrorHandlingMiddleware 错误处理中间件
func ErrorHandlingMiddleware(log logger.Logger) func(GinContext) {
	return func(c GinContext) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("Panic recovered",
					logger.Any("error", err),
					logger.String("path", c.Request().URL.Path),
					logger.String("method", c.Request().Method))

				c.AbortWithStatusJSON(http.StatusInternalServerError, map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "INTERNAL_ERROR",
						"message": "服务器内部错误",
					},
				})
			}
		}()

		c.Next()
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() func(GinContext) {
	return func(c GinContext) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			// 生成新的请求ID
			requestID = generateRequestID()
		}

		c.Set("request_id", requestID)
		c.Writer().Header().Set("X-Request-ID", requestID)

		c.Next()
	}
}

// AuthMiddleware 认证中间件
func AuthMiddleware(log logger.Logger) func(GinContext) {
	return func(c GinContext) {
		// 这里可以实现JWT或其他认证逻辑
		// 简化实现，实际项目中需要验证token

		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			log.Warn("Missing user ID in request",
				logger.String("path", c.Request().URL.Path))

			c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "UNAUTHORIZED",
					"message": "缺少用户认证信息",
				},
			})
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}

// ValidationMiddleware 参数验证中间件
func ValidationMiddleware(log logger.Logger) func(GinContext) {
	return func(c GinContext) {
		// 这里可以实现通用的参数验证逻辑
		c.Next()
	}
}

// TimeoutMiddleware 超时中间件
func TimeoutMiddleware(timeout time.Duration, log logger.Logger) func(GinContext) {
	return func(c GinContext) {
		// 这里可以实现请求超时控制
		// 简化实现，实际项目中需要使用context.WithTimeout

		start := time.Now()
		c.Next()

		if time.Since(start) > timeout {
			log.Warn("Request timeout",
				logger.String("path", c.Request().URL.Path),
				logger.Duration("duration", time.Since(start)),
				logger.Duration("timeout", timeout))
		}
	}
}

// 工具函数

// generateRequestID 生成请求ID
func generateRequestID() string {
	// 简化实现，实际项目中可以使用UUID或其他算法
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

// GetUserID 从上下文获取用户ID
func GetUserID(c GinContext) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

// GetRequestID 从上下文获取请求ID
func GetRequestID(c GinContext) string {
	if requestID, exists := c.Get("request_id"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}
