package viewer_stats

import (
	"ecom/internal/controller/viewer_stats"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ViewerStatsRouter struct{}

func (urr *ViewerStatsRouter) InitUserRecommendationRouter(Router *gin.RouterGroup) {
	viewerStatsRouter := Router.Group("viewer-stats")
	viewerStatsRouter.Use(middlewares.BasicAuthMiddleware())
	{
		viewerStatsRouter.POST("", viewer_stats.ViewerStats.CreateViewerStats)
		viewerStatsRouter.GET("", viewer_stats.ViewerStats.GetViewerStatsByFilters)
		viewerStatsRouter.GET("/:id", viewer_stats.ViewerStats.GetViewerStatsByID)
		viewerStatsRouter.PUT("/:id", viewer_stats.ViewerStats.UpdateViewerStats)
		viewerStatsRouter.DELETE("/:id", viewer_stats.ViewerStats.DeleteViewerStats)
		viewerStatsRouter.GET("/user/:user_id", viewer_stats.ViewerStats.GetViewerStatsByUserID)
		viewerStatsRouter.GET("/stats/:user_id", viewer_stats.ViewerStats.GetViewerStatistics)
	}
}
