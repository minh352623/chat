package logs

import (
	"ecom/internal/model"
	"ecom/internal/service/logs"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogController struct {
}

var Log = new(LogController)

// @Summary Get logs by action
// @Description Get logs by action
// @Tags Logs
// @Accept json
// @Produce json
// @Param action query string true "Action"
// @Success 200 {array} model.Log
// @Router /logs/action [get]
func (c *LogController) GetLogsByAction(ctx *gin.Context) {
	action := ctx.Query("action")
	logs, err := logs.LogService().GetLogsByAction(ctx, action)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, logs)
}

// @Summary Create log
// @Description Create log
// @Tags Logs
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
	err := logs.LogService().CreateLog(log)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "Create log success")
}
