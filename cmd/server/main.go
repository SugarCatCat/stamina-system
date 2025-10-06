package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hildam/stamina-system/internal/config"
	"github.com/hildam/stamina-system/internal/event"
	"github.com/hildam/stamina-system/internal/handler"
	"github.com/hildam/stamina-system/internal/repository"
	"github.com/hildam/stamina-system/internal/service"
	pkglogger "github.com/hildam/stamina-system/pkg/logger"
	"github.com/hildam/stamina-system/pkg/metrics"
)

var (
	// 构建信息，通过ldflags注入
	Version   = "dev"
	BuildTime = "unknown"
	GoVersion = "unknown"
)

func main() {
	// 解析命令行参数
	var configPath string
	flag.StringVar(&configPath, "config", "config/config.yaml", "配置文件路径")
	flag.Parse()

	// 打印版本信息
	fmt.Printf("Stamina System %s (built with %s at %s)\n", Version, GoVersion, BuildTime)

	// 加载配置
	configManager := config.NewManager()
	if err := configManager.Load(configPath); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	cfg := configManager.Get()

	// 初始化日志
	logger, err := pkglogger.NewLogger(&cfg.Log)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting Stamina System",
		pkglogger.String("version", Version),
		pkglogger.String("config_path", configPath))

	// 初始化监控指标
	var metricsInstance *metrics.Metrics
	if cfg.Metrics.Enabled {
		metricsInstance = metrics.NewMetrics()
		logger.Info("Metrics enabled", pkglogger.String("path", cfg.Metrics.Path))
	}

	// 初始化应用
	app, err := initializeApp(cfg, logger, metricsInstance)
	if err != nil {
		logger.Fatal("Failed to initialize application", pkglogger.Error(err))
	}
	defer app.Close()

	// 启动HTTP服务器
	server := &http.Server{
		Addr:         cfg.GetServerAddr(),
		Handler:      app.Handler(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// 启动监控服务器
	var metricsServer *http.Server
	if cfg.Metrics.Enabled {
		metricsServer = &http.Server{
			Addr:    cfg.GetMetricsAddr(),
			Handler: metricsInstance.Handler(),
		}

		go func() {
			logger.Info("Starting metrics server", pkglogger.String("addr", cfg.GetMetricsAddr()))
			if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Error("Metrics server failed", pkglogger.Error(err))
			}
		}()
	}

	// 启动主服务器
	go func() {
		logger.Info("Starting HTTP server", pkglogger.String("addr", cfg.GetServerAddr()))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server failed", pkglogger.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down servers...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭主服务器
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown failed", pkglogger.Error(err))
	}

	// 关闭监控服务器
	if metricsServer != nil {
		if err := metricsServer.Shutdown(ctx); err != nil {
			logger.Error("Metrics server shutdown failed", pkglogger.Error(err))
		}
	}

	logger.Info("Servers stopped")
}

// App 应用程序结构
type App struct {
	config     *config.Config
	logger     pkglogger.Logger
	metrics    *metrics.Metrics
	repository repository.StaminaRepository
	publisher  event.Publisher
	service    service.StaminaService
	handler    *handler.StaminaHandler
	router     http.Handler
}

// initializeApp 初始化应用程序
func initializeApp(cfg *config.Config, logger pkglogger.Logger, metrics *metrics.Metrics) (*App, error) {
	app := &App{
		config:  cfg,
		logger:  logger,
		metrics: metrics,
	}

	// 初始化Redis客户端（简化实现）
	// 实际项目中需要使用真实的Redis客户端
	logger.Info("Initializing Redis client")

	// 初始化仓库层
	app.repository = repository.NewRedisStaminaRepository(nil, logger, nil)

	// 初始化事件发布器
	app.publisher = event.NewAsyncPublisher(logger, 1000)

	// 添加事件处理器
	if asyncPub, ok := app.publisher.(*event.AsyncPublisher); ok {
		asyncPub.AddHandler(event.NewLoggingEventHandler(logger))
		asyncPub.AddHandler(event.NewMetricsEventHandler(logger))
	}

	// 初始化服务层
	app.service = service.NewStaminaService(
		app.repository,
		app.publisher,
		&cfg.Stamina,
		logger,
		metrics,
	)

	// 初始化处理器
	app.handler = handler.NewStaminaHandler(app.service, logger)

	// 初始化路由
	app.router = app.setupRoutes()

	logger.Info("Application initialized successfully")
	return app, nil
}

// setupRoutes 设置路由
func (app *App) setupRoutes() http.Handler {
	// 这里应该使用Gin框架，但为了避免导入问题，使用简化实现
	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true,"data":{"status":"healthy"}}`))
	})

	// 体力相关接口（简化实现）
	mux.HandleFunc("/api/v1/stamina/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true,"data":{"message":"Stamina API"}}`))
	})

	app.logger.Info("Routes configured")
	return mux
}

// Handler 获取HTTP处理器
func (app *App) Handler() http.Handler {
	return app.router
}

// Close 关闭应用程序
func (app *App) Close() error {
	app.logger.Info("Closing application...")

	// 关闭事件发布器
	if app.publisher != nil {
		if err := app.publisher.Close(); err != nil {
			app.logger.Error("Failed to close event publisher", pkglogger.Error(err))
		}
	}

	app.logger.Info("Application closed")
	return nil
}

// 工具函数

// getEnv 获取环境变量
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// isProduction 判断是否为生产环境
func isProduction() bool {
	return getEnv("GO_ENV", "development") == "production"
}
