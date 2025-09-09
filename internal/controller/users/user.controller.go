package users

import (
	"ecom/internal/service/user"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

var User = new(UserController)

// @Summary Check channel event
// @Description Check channel event
// @Tags Users
// @Accept json
// @Produce json
// @Router /users/check-channel-event [post]
func (c *UserController) CheckChannelEvent(ctx *gin.Context) {
	var req interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	err := user.UserService().CheckChannelEvent(ctx, req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// @Summary Get combo filter
// @Description Get combo filter
// @Tags Users
// @Accept json
// @Produce json
// @Router /users/combo-filter [get]
func (c *UserController) GetComboFilter(ctx *gin.Context) {
	data, err := user.UserService().GetComboFilter(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, data)
}
