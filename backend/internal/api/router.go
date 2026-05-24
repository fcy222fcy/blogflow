package api

import (
	aiapi "blogflow/internal/api/v1/ai"
	authapi "blogflow/internal/api/v1/auth"
	"blogflow/internal/api/v1/content"
	"blogflow/internal/api/v1/health"
	"blogflow/internal/api/v1/home"
	"blogflow/internal/middleware"
	"blogflow/internal/service"
	"blogflow/pkg/auth"

	"github.com/gin-gonic/gin"
)

// NewRouter 创建并配置Gin路由引擎
func NewRouter(homeService service.HomeService, contentService service.ContentService, authService service.AuthService, aiService service.AIService, tokenManager *auth.TokenManager) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	engine := gin.New()
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	health.NewController().RegisterRoutes(engine)

	apiV1 := engine.Group("/api")
	home.NewController(homeService).RegisterRoutes(apiV1)
	contentController := content.NewController(contentService)
	contentController.RegisterRoutes(apiV1)
	contentController.RegisterProtectedRoutes(apiV1, middleware.Auth(tokenManager))
	aiapi.NewController(aiService).RegisterProtectedRoutes(apiV1, middleware.Auth(tokenManager))
	authapi.NewController(authService).RegisterRoutes(apiV1, middleware.Auth(tokenManager))

	return engine
}
