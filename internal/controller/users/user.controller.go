package users

import (
	"ecom/internal/model"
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

// @Summary Get users from combo filter
// @Description Get users from combo filter
// @Tags Users
// @Accept json
// @Produce json
// @Param query query model.PaginationRequest true "Pagination Request"
// @Param request body model.ConditionDto true "Condition DTO"
// @Router /users/combo-filter [post]
func (c *UserController) GetUserFromComboFilter(ctx *gin.Context) {
	var params model.PaginationRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var req *model.ConditionDto
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	data, err := user.UserService().GetUserFromComboFilter(ctx, req, &params)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, data)
}
