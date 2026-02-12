package activities

import (
	"ecom/internal/service/activities"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var Activities = new(ActivitiesController)

type ActivitiesController struct{}

// GetActivityById godoc
// @Summary Get activity by ID (post or chat room)
// @Description Returns an activity item by id if accessible by the user
// @Tags User - Activities
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Activity ID"
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /activities/{id} [get]
func (c *ActivitiesController) GetActivityById(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	id := ctx.Param("id")
	res, err := activities.ActivityService().GetActivityById(ctx, id, userInfo.Sub.String(), apiKey, userInfo.Email)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, res)
}

// ListActivities godoc
// @Summary List activities (posts + chat rooms)
// @Description Cursor-based feed combining posts and chat rooms visible to the user
// @Tags User - Activities
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Page size (default: 20, max: 50)"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /activities [get]
func (c *ActivitiesController) ListActivities(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	cursor := ctx.Query("cursor")
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}

	res, err := activities.ActivityService().ListActivities(ctx, cursor, limit, userInfo.Sub.String(), apiKey, userInfo.Email)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}
