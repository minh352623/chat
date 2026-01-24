package reels

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/logs"
	"ecom/internal/service/reels"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var ReelSchedules = new(ReelScheduleController)

type ReelScheduleController struct{}

func NewReelScheduleController() *ReelScheduleController {
	return &ReelScheduleController{}
}

// CreateReelSchedule godoc
// @Summary Create a new reel schedule
// @Description Create a new schedule for publishing a reel at a specific time
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateReelScheduleArgs true "Create schedule request"
// @Success 201 {object} model.ReelSchedule
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules [post]
func (c *ReelScheduleController) CreateReelSchedule(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.CreateReelScheduleArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Validate scheduled time is in the future
	if req.ScheduledAt.Before(time.Now()) {
		response.ErrorResponse(ctx, response.InvalidRequest, "Scheduled time must be in the future")
		return
	}

	schedule, err := reels.ReelScheduleService().CreateSchedule(ctx, userInfo.Sub.String(), req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	// Create log entry for schedule creation
	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionCreateReelSchedule,
		Email:  userInfo.Email,
		Before: nil,
		After: map[string]interface{}{
			"schedule_id":  schedule.ID.Hex(),
			"reel_id":      schedule.ReelID,
			"scheduled_at": schedule.ScheduledAt,
			"status":       schedule.Status,
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for create reel schedule", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusCreated, schedule)
}

// CreateReelSchedulesBatch godoc
// @Summary Create multiple reel schedules
// @Description Create multiple schedules for different reels at once
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateReelSchedulesBatchArgs true "Create schedules batch request"
// @Success 201 {object} model.CreateReelSchedulesBatchResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules/batch [post]
func (c *ReelScheduleController) CreateReelSchedulesBatch(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.CreateReelSchedulesBatchArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if len(req.Schedules) > 50 {
		response.ErrorResponse(ctx, response.InvalidRequest, "Maximum 50 schedules allowed per batch")
		return
	}

	result, err := reels.ReelScheduleService().CreateSchedulesBatch(ctx, userInfo.Sub.String(), req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionCreateReelSchedulesBatch,
		Email:  userInfo.Email,
		Before: nil,
		After: map[string]interface{}{
			"total_schedules": result.Total,
			"success_count":   result.SuccessCount,
			"failure_count":   result.FailureCount,
			"successful_ids": func() []string {
				ids := make([]string, len(result.Successful))
				for i, schedule := range result.Successful {
					ids[i] = schedule.ID.Hex()
				}
				return ids
			}(),
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for create reel schedules batch", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusCreated, result)
}

// CreateReelImportsBatch godoc
// @Summary Create multiple reel imports with URLs
// @Description Create multiple reel imports using media URLs instead of files
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateReelImportsBatchArgs true "Create reel imports batch request"
// @Success 201 {object} model.CreateReelImportsBatchResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules/imports/batch [post]
func (c *ReelScheduleController) CreateReelImportsBatch(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.CreateReelImportsBatchArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if len(req.Imports) > 50 {
		response.ErrorResponse(ctx, response.InvalidRequest, "Maximum 50 imports allowed per batch")
		return
	}

	result, err := reels.ReelScheduleService().CreateReelImportsBatch(ctx, userInfo.Sub.String(), req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionCreateReelImportsBatch,
		Email:  userInfo.Email,
		Before: nil,
		After: map[string]interface{}{
			"total_imports": result.Total,
			"success_count": result.SuccessCount,
			"failure_count": result.FailureCount,
			"successful_ids": func() []string {
				ids := make([]string, len(result.Successful))
				for i, importResult := range result.Successful {
					ids[i] = importResult.ID.Hex()
				}
				return ids
			}(),
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for create reel imports batch", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusCreated, result)
}

// ListReelSchedules godoc
// @Summary List reel schedules
// @Description Get paginated list of reel schedules with optional filters
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Param status query string false "Filter by status"
// @Param reel_id query string false "Filter by reel ID"
// @Success 200 {object} model.ReelSchedulePaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules [get]
func (c *ReelScheduleController) ListReelSchedules(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params model.ReelSchedulePaginationParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := reels.ReelScheduleService().ListSchedules(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetReelScheduleDetail godoc
// @Summary Get reel schedule detail
// @Description Get detailed information about a specific reel schedule
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Schedule ID"
// @Success 200 {object} model.ReelSchedule
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules/{id} [get]
func (c *ReelScheduleController) GetReelScheduleDetail(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	scheduleID := ctx.Param("id")
	if scheduleID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Schedule ID is required")
		return
	}

	schedule, err := reels.ReelScheduleService().GetScheduleDetail(ctx, scheduleID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, schedule)
}

// UpdateReelSchedule godoc
// @Summary Update reel schedule
// @Description Update an existing reel schedule
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Schedule ID"
// @Param request body model.UpdateReelScheduleArgs true "Update schedule request"
// @Success 200 {object} model.ReelSchedule
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules/{id} [put]
func (c *ReelScheduleController) UpdateReelSchedule(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	scheduleID := ctx.Param("id")
	if scheduleID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Schedule ID is required")
		return
	}

	var req model.UpdateReelScheduleArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	currentSchedule, err := reels.ReelScheduleService().GetScheduleDetail(ctx, scheduleID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "Schedule not found")
		return
	}

	if req.ScheduledAt != nil && req.ScheduledAt.Before(time.Now()) {
		response.ErrorResponse(ctx, response.InvalidRequest, "Scheduled time must be in the future")
		return
	}

	schedule, err := reels.ReelScheduleService().UpdateSchedule(ctx, userInfo.Sub.String(), scheduleID, req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionUpdateReelSchedule,
		Email:  userInfo.Email,
		Before: map[string]interface{}{
			"schedule_id":  currentSchedule.ID.Hex(),
			"reel_id":      currentSchedule.ReelID,
			"scheduled_at": currentSchedule.ScheduledAt,
			"status":       currentSchedule.Status,
		},
		After: map[string]interface{}{
			"schedule_id":  schedule.ID.Hex(),
			"reel_id":      schedule.ReelID,
			"scheduled_at": schedule.ScheduledAt,
			"status":       schedule.Status,
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for update reel schedule", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusOK, schedule)
}

// DeleteReelSchedule godoc
// @Summary Delete reel schedule
// @Description Delete a reel schedule by ID
// @Tags Dashboard - Reel Schedules
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Schedule ID"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/schedules/{id} [delete]
func (c *ReelScheduleController) DeleteReelSchedule(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	scheduleID := ctx.Param("id")
	if scheduleID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Schedule ID is required")
		return
	}

	// Get current schedule for logging
	currentSchedule, err := reels.ReelScheduleService().GetScheduleDetail(ctx, scheduleID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "Schedule not found")
		return
	}

	err = reels.ReelScheduleService().DeleteSchedule(ctx, userInfo.Sub.String(), scheduleID)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	// Create log entry for schedule deletion
	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionDeleteReelSchedule,
		Email:  userInfo.Email,
		Before: map[string]interface{}{
			"schedule_id":  currentSchedule.ID.Hex(),
			"reel_id":      currentSchedule.ReelID,
			"scheduled_at": currentSchedule.ScheduledAt,
			"status":       currentSchedule.Status,
		},
		After: nil,
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for delete reel schedule", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Schedule deleted successfully",
		"id":      scheduleID,
	})
}
