package report

import (
	"ecom/internal/controller/report"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ReportRouter struct{}

func (ur *ReportRouter) InitReportRouter(Router *gin.RouterGroup) {
	reportRouter := Router.Group("reports")
	reportRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reportRouter.POST("", report.Report.CreateReport)
	}
}
