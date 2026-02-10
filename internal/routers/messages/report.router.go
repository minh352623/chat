package messages

import (
	"ecom/internal/controller/messages"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ReportRouter struct{}

func (ur *ReportRouter) InitReportRouter(Router *gin.RouterGroup) {
	reportRouter := Router.Group("messages/reports")
	reportRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reportRouter.POST("", messages.Report.CreateReport)
	}
}
