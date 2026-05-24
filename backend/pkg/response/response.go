package response

import (
	"net/http"

	bizerrors "blogflow/pkg/errors"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageResponse struct {
	List      interface{} `json:"list"`
	Total     int64       `json:"total"`
	Page      int         `json:"page"`
	Size      int         `json:"size"`
	TotalPage int         `json:"total_page"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{
		Code:    bizerrors.CodeSuccess,
		Message: "成功",
		Data:    data,
	})
}

func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Body{
		Code:    bizerrors.CodeBadRequest,
		Message: message,
	})
}

func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Body{
		Code:    bizerrors.CodeUnauthorized,
		Message: message,
	})
}

func BizError(c *gin.Context, err error) {
	if err == nil {
		Success(c, nil)
		return
	}

	if bizErr, ok := err.(*bizerrors.Error); ok {
		c.JSON(http.StatusOK, Body{
			Code:    bizErr.Code,
			Message: bizErr.Message,
		})
		return
	}

	c.JSON(http.StatusOK, Body{
		Code:    bizerrors.CodeServerError,
		Message: err.Error(),
	})
}
