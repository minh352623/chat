package viewer_stats

import (
	"ecom/internal/model"
	"ecom/internal/service/viewer_stats"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var ViewerStats = new(ViewerStatsController)

type ViewerStatsController struct{}

func NewViewerStatsController() *ViewerStatsController {
	return &ViewerStatsController{}
}

// CreateViewerStats godoc
// @Summary Create a new viewer stats record
// @Description Create a new viewer stats record with user preferences
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreateViewStatsArgs true "Create Viewer Stats"
// @Success 201 {object} model.ViewStats
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats [post]
func (c *ViewerStatsController) CreateViewerStats(ctx *gin.Context) {
	var args model.CreateViewStatsArgs

	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Validate UUID format for user ID
	if _, err := uuid.Parse(args.UserID); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid user ID format")
		return
	}

	result, err := viewer_stats.UserRecommendationService().CreateViewerStats(ctx, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, result)
}

// GetViewerStatsByID godoc
// @Summary Get viewer stats by ID
// @Description Get a specific viewer stats record by its ID
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Viewer Stats ID"
// @Success 200 {object} model.ViewStats
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats/{id} [get]
func (c *ViewerStatsController) GetViewerStatsByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	result, err := viewer_stats.UserRecommendationService().GetViewerStatsByID(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetViewerStatsByUserID godoc
// @Summary Get viewer stats by user ID
// @Description Get all viewer stats for a specific user
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param user_id path string true "User ID"
// @Param query query model.ViewStatsPaginationParams false "Pagination parameters"
// @Success 200 {object} model.ViewerStatsPaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats/user/{user_id} [get]
func (c *ViewerStatsController) GetViewerStatsByUserID(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "User ID is required")
		return
	}

	var pagination model.ViewStatsPaginationParams
	if err := ctx.ShouldBindQuery(&pagination); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := viewer_stats.UserRecommendationService().GetViewerStatsByUserID(ctx, userID, pagination)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// UpdateViewerStats godoc
// @Summary Update viewer stats
// @Description Update an existing viewer stats record
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Viewer Stats ID"
// @Param body body model.UpdateViewStatsArgs true "Update Viewer Stats"
// @Success 200 {object} model.ViewStats
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats/{id} [put]
func (c *ViewerStatsController) UpdateViewerStats(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	var args model.UpdateViewStatsArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := viewer_stats.UserRecommendationService().UpdateViewerStats(ctx, id, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// DeleteViewerStats godoc
// @Summary Delete viewer stats
// @Description Delete a viewer stats record by its ID
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Viewer Stats ID"
// @Success 204
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats/{id} [delete]
func (c *ViewerStatsController) DeleteViewerStats(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.ErrorResponse(ctx, response.BadRequest, "ID is required")
		return
	}

	err := viewer_stats.UserRecommendationService().DeleteViewerStats(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
}

// GetViewerStatsByFilters godoc
// @Summary Get viewer stats by filters
// @Description Get viewer stats with advanced filtering
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ViewStatsPaginationParams false "Pagination and filter parameters"
// @Success 200 {object} model.ViewerStatsPaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats [get]
func (c *ViewerStatsController) GetViewerStatsByFilters(ctx *gin.Context) {
	var pagination model.ViewStatsPaginationParams
	if err := ctx.ShouldBindQuery(&pagination); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Build filters from query parameters
	filters := model.ViewerStatsFilters{}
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

	result, err := viewer_stats.UserRecommendationService().GetViewerStatsByFilters(ctx, filters, pagination)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetViewerStatistics godoc
// @Summary Get viewer statistics
// @Description Get statistics for viewer stats
// @Tags Viewer Stats
// @Accept json
// @Produce json
// @Security bearerToken
// @Param user_id path string true "User ID"
// @Success 200 {object} model.ViewerStatistic
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /viewer-stats/stats/{user_id} [get]
func (c *ViewerStatsController) GetViewerStatistics(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "User ID is required")
		return
	}

	result, err := viewer_stats.UserRecommendationService().GetViewerStatistic(ctx, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
