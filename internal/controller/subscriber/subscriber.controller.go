package subscriber

import (
	"ecom/internal/model"
	"ecom/internal/service/subscriber"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var Subscriber = new(Controller)

type Controller struct{}

func NewSubscriberController() *Controller {
	return &Controller{}
}

// CreateSubscriber godoc
// @Summary Create a new subscriber record
// @Description Create a new subscriber record with user preferences
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param body body model.CreateSubscriberArgs true "Create Subscriber"
// @Success 201 {object} model.Subscriber
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber [post]
func (c *Controller) CreateSubscriber(ctx *gin.Context) {
	var args model.CreateSubscriberArgs

	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Validate UUID format for user ID
	if _, err := uuid.Parse(args.UserID); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid user ID format")
		return
	}

	result, err := subscriber.SubscriberService().CreateSubscriber(ctx, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, result)
}

// GetSubscriberByID godoc
// @Summary Get subscriber by ID
// @Description Get a specific subscriber record by its ID
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param id path string true "Subscriber ID"
// @Success 200 {object} model.Subscriber
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber/{id} [get]
func (c *Controller) GetSubscriberByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	result, err := subscriber.SubscriberService().GetSubscriberByID(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetSubscriberByUserID godoc
// @Summary Get subscriber by user ID
// @Description Get all subscribers for a specific user
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param user_id path string true "User ID"
// @Param query query model.SubscriberPaginationParams false "Pagination parameters"
// @Success 200 {object} model.SubscriberPaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber/user/{user_id} [get]
func (c *Controller) GetSubscriberByUserID(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "User ID is required")
		return
	}

	var pagination model.SubscriberPaginationParams
	if err := ctx.ShouldBindQuery(&pagination); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := subscriber.SubscriberService().GetSubscriberByUserID(ctx, userID, pagination)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// UpdateSubscriber godoc
// @Summary Update subscriber
// @Description Update an existing subscriber record
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAtuh
// @Param id path string true "Subscriber ID"
// @Param body body model.UpdateSubscriberArgs true "Update Subscriber"
// @Success 200 {object} model.Subscriber
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber/{id} [put]
func (c *Controller) UpdateSubscriber(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	var args model.UpdateSubscriberArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := subscriber.SubscriberService().UpdateSubscriber(ctx, id, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// DeleteSubscriber godoc
// @Summary Delete subscriber
// @Description Delete a subscriber record by its ID
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param id path string true "Subscriber ID"
// @Success 204
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber/{id} [delete]
func (c *Controller) DeleteSubscriber(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	err := subscriber.SubscriberService().DeleteSubscriber(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
}

// GetSubscriberByFilters godoc
// @Summary Get subscriber by filters
// @Description Get subscribers with advanced filtering
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param query query model.SubscriberPaginationParams false "Pagination and filter parameters"
// @Success 200 {object} model.SubscriberPaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber [get]
func (c *Controller) GetSubscriberByFilters(ctx *gin.Context) {
	var pagination model.SubscriberPaginationParams
	if err := ctx.ShouldBindQuery(&pagination); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Build filters from query parameters
	filters := model.SubscriberFilters{}
	if pagination.UserID != nil && *pagination.UserID != "" {
		filters.UserID = pagination.UserID
	}
	if pagination.Gender != nil && *pagination.Gender != "" {
		filters.Gender = pagination.Gender
	}
	if pagination.Region != nil && *pagination.Region != "" {
		filters.Region = pagination.Region
	}
	if pagination.Device != nil && *pagination.Device != "" {
		filters.DeviceType = pagination.Device
	}

	result, err := subscriber.SubscriberService().GetSubscriberByFilters(ctx, filters, pagination)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetSubscriberStatistics godoc
// @Summary Get subscriber statistics
// @Description Get statistics for subscribers
// @Tags Subscriber
// @Accept json
// @Produce json
// @Security basicAuth
// @Param user_id path string true "User ID"
// @Success 200 {object} model.SubscriberStatistic
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /subscriber/stats/{user_id} [get]
func (c *Controller) GetSubscriberStatistics(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "User ID is required")
		return
	}

	result, err := subscriber.SubscriberService().GetSubscriberStatistic(ctx, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
