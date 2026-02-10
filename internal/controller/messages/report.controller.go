package messages

import (
	"ecom/internal/model"
	"ecom/internal/service/chat"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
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

	err = chat.ReportService().CreateReport(ctx, &report)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, map[string]string{"message": "Report submitted successfully"})
}
