package logs

import (
	"ecom/internal/model"
	"ecom/internal/service/logs"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogController struct {
}

var Log = new(LogController)

// GetLogsByAction @Summary Get logs by action
// @Description Get logs by action
// @Tags Dashboard - Logs
// @Accept json
// @Produce json
// @Param query query vo.GetLogsByActionReq true "query"
// @Success 200 {array} model.Log
// @Router /logs/action [get]
func (c *LogController) GetLogsByAction(ctx *gin.Context) {
	var req vo.GetLogsByActionReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 10
	}

	logs, err := logs.LogService().GetLogsByAction(ctx, req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, logs)
}

// GetLogsPaginated @Summary Get logs with pagination
// @Description Get logs with pagination and optional filters
// @Tags Dashboard - Logs
// @Accept json
// @Produce json
// @Param actions query []string false "Filter by multiple actions"
// @Param platforms query []string false "Filter by platforms (based on after.platforms field)"
// @Param from_date query string false "Filter by created_at start date (RFC3339 format)"
// @Param to_date query string false "Filter by created_at end date (RFC3339 format)"
// @Param updated_from_date query string false "Filter by updated_at start date (RFC3339 format)"
// @Param updated_to_date query string false "Filter by updated_at end date (RFC3339 format)"
// @Param search query string false "Search in after.title, after.description, after.items.title, after.items.description"
// @Param page query int false "Page number" minimum(1)
// @Param limit query int false "Items per page" minimum(1) maximum(100)
// @Success 200 {object} vo.GetLogsPaginatedRes
// @Router /logs [get]
func (c *LogController) GetLogsPaginated(ctx *gin.Context) {
	var req vo.GetLogsPaginatedReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	result, err := logs.LogService().GetLogsPaginated(ctx, req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, result)
}

// @Summary Create log
// @Description Create log
// @Tags Dashboard - Logs
// @Accept json
// @Produce json
// @Param log body model.Log true "Log"
// @Success 200 {object} model.Log
// @Router /logs [post]
func (c *LogController) CreateLog(ctx *gin.Context) {
	var log model.Log
	if err := ctx.ShouldBindJSON(&log); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	err := logs.LogService().CreateLog(ctx, log)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "Create log success")
}

// GetLogByID @Summary Get log by ID
// @Description Get a single log entry by its ID
// @Tags Dashboard - Logs
// @Accept json
// @Produce json
// @Param id path string true "Log ID"
// @Success 200 {object} model.Log
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /logs/{id} [get]
func (c *LogController) GetLogByID(ctx *gin.Context) {
	logID := ctx.Param("id")
	if logID == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Log ID is required")
		return
	}

	log, err := logs.LogService().GetLogByID(ctx, logID)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, log)
}
