package auth

import (
	"blogflow/internal/middleware"
	dtorequest "blogflow/internal/model/dto/request"
	"blogflow/internal/service"
	"blogflow/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	authService service.AuthService
}

func NewController(authService service.AuthService) *Controller {
	return &Controller{authService: authService}
}

func (ctrl *Controller) RegisterRoutes(r gin.IRouter, authMiddleware gin.HandlerFunc) {
	group := r.Group("/auth")
	group.POST("/register", ctrl.Register)
	group.POST("/login", ctrl.Login)
	group.GET("/me", authMiddleware, ctrl.Me)
}

func (ctrl *Controller) Register(c *gin.Context) {
	var req dtorequest.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	data, err := ctrl.authService.Register(c.Request.Context(), req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}

func (ctrl *Controller) Login(c *gin.Context) {
	var req dtorequest.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	data, err := ctrl.authService.Login(c.Request.Context(), req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}

func (ctrl *Controller) Me(c *gin.Context) {
	userID, ok := c.Get(middleware.UserIDKey)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	data, err := ctrl.authService.CurrentUser(c.Request.Context(), userID.(uint))
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}
