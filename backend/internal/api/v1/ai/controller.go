package ai

import (
	dtorequest "blogflow/internal/model/dto/request"
	"blogflow/internal/service"
	"blogflow/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	aiService service.AIService
}

func NewController(aiService service.AIService) *Controller {
	return &Controller{aiService: aiService}
}

func (ctrl *Controller) RegisterProtectedRoutes(r gin.IRouter, authMiddleware gin.HandlerFunc) {
	r.POST("/ai/assist", authMiddleware, ctrl.Assist)
}

func (ctrl *Controller) Assist(c *gin.Context) {
	var req dtorequest.AssistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	data, err := ctrl.aiService.Assist(c.Request.Context(), req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}
