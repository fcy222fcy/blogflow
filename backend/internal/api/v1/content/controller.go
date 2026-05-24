package content

import (
	"blogflow/internal/middleware"
	dtorequest "blogflow/internal/model/dto/request"
	"blogflow/internal/service"
	"blogflow/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	contentService service.ContentService
}

func NewController(contentService service.ContentService) *Controller {
	return &Controller{contentService: contentService}
}

func (ctrl *Controller) RegisterRoutes(r gin.IRouter) {
	r.GET("/categories", ctrl.ListCategories)
	r.GET("/categories/:slug/posts", ctrl.ListPostsByCategory)
	r.GET("/posts/:id", ctrl.GetPost)
}

func (ctrl *Controller) RegisterProtectedRoutes(r gin.IRouter, authMiddleware gin.HandlerFunc) {
	r.POST("/posts", authMiddleware, ctrl.CreatePost)
}

func (ctrl *Controller) ListCategories(c *gin.Context) {
	data, err := ctrl.contentService.ListCategories(c.Request.Context())
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}

func (ctrl *Controller) ListPostsByCategory(c *gin.Context) {
	data, err := ctrl.contentService.ListPostsByCategory(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}

func (ctrl *Controller) GetPost(c *gin.Context) {
	data, err := ctrl.contentService.GetPost(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}

func (ctrl *Controller) CreatePost(c *gin.Context) {
	var req dtorequest.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	username, _ := c.Get(middleware.UsernameKey)
	data, err := ctrl.contentService.CreatePost(c.Request.Context(), req, username.(string))
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, data)
}
