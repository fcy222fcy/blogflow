package home

import (
	"blogflow/internal/service"
	"blogflow/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	homeService service.HomeService
}

func NewController(homeService service.HomeService) *Controller {
	return &Controller{homeService: homeService}
}

func (ctrl *Controller) RegisterRoutes(r gin.IRouter) {
	r.GET("/home", ctrl.GetHome)
}

func (ctrl *Controller) GetHome(c *gin.Context) {
	data, err := ctrl.homeService.GetHome(c.Request.Context())
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}
