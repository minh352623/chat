package messages

import (
	"ecom/internal/domain"
	"ecom/internal/model"
	"ecom/internal/service/chat"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var Report = new(ReportController)

type ReportController struct{}

// @Summary Report a message
// @Description Report a message for violation
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param body body model.ReportMessage true "Report data"
// @Param api_key query string true "API Key"
// @Success 201 {object} map[string]string
// @Router /messages/reports [post]
// @Security bearerToken
func (c *ReportController) CreateReport(ctx *gin.Context) {
	var report model.ReportMessage
	if err := ctx.ShouldBindJSON(&report); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	report.ReporterID = userInfo.Sub.String()
	apiKey := ctx.Query("api_key")
	err = chat.ReportService().CreateReport(ctx, &report, apiKey)
	if err != nil {
		if errors.Is(err, domain.ErrReportPending) {
			response.ErrorResponse(ctx, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, domain.ErrMessageNotFound) {
			response.ErrorResponse(ctx, http.StatusNotFound, err.Error())
			return
		}
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, map[string]string{"message": "Report submitted successfully"})
}
