package app

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"blogflow/internal/api"
	"blogflow/internal/repository"
	"blogflow/internal/service"
	"blogflow/pkg/auth"
	"blogflow/pkg/config"
	"blogflow/pkg/database"
	"blogflow/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	config *config.Config
	logger *zap.Logger
	db     *gorm.DB
	router http.Handler
}

// New 创建并初始化应用程序实例
func New() (*App, error) {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		return nil, err
	}

	log, err := logger.New(cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	db, err := database.NewMySQL(cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("init mysql: %w", err)
	}
	if err := database.AutoMigrateContent(db); err != nil {
		return nil, fmt.Errorf("migrate content: %w", err)
	}
	if err := database.AutoMigrateAuth(db); err != nil {
		return nil, fmt.Errorf("migrate auth: %w", err)
	}

	homeRepo := repository.NewHomeRepository(db)
	homeSvc := service.NewHomeService(homeRepo)
	contentRepo := repository.NewContentRepository(db)
	contentSvc := service.NewContentService(contentRepo)
	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, time.Duration(cfg.JWT.ExpiresHours)*time.Hour)
	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, tokenManager)
	aiSvc := service.NewAIService(envOrDefault("AI_BASE_URL", "http://127.0.0.1:11434"), envOrDefault("AI_MODEL", "qwen3:8b"))

	return &App{
		config: cfg,
		logger: log,
		db:     db,
		router: api.NewRouter(homeSvc, contentSvc, authSvc, aiSvc, tokenManager),
	}, nil
}

// Run 启动HTTP服务器
func (a *App) Run() error {
	addr := fmt.Sprintf("%s:%d", a.config.Server.Host, a.config.Server.Port)
	a.logger.Info("starting server", zap.String("addr", addr))
	return http.ListenAndServe(addr, a.router)
}

// envOrDefault 获取环境变量，如果为空则返回默认值
func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
