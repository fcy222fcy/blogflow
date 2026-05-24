package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct{}

// NewController 创建健康检查控制器实例
func NewController() *Controller {
	return &Controller{}
}

// RegisterRoutes 注册健康检查相关路由
func (ctrl *Controller) RegisterRoutes(r gin.IRouter) {
	r.GET("/", ctrl.Root)
}

// Root 根路径处理器，返回API状态信息
func (ctrl *Controller) Root(c *gin.Context) {
	c.String(http.StatusOK, "智笔 API 已启动")
}
