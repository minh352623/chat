package reels

import (
	"ecom/internal/controller/reels"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ReelRouter struct{}

func (pr *ReelRouter) InitReelRouter(Router *gin.RouterGroup) {
	reelRouter := Router.Group("reels")
	reelRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelRouter.GET("/reacts", reels.Reels.GetUserLikedReels)
		reelRouter.GET("/my-reels", reels.Reels.MyVideos)
		reelRouter.POST("", reels.Reels.CreateReel)
		reelRouter.POST("/article", reels.Reels.CreateArticleForUser)
		reelRouter.POST("/:id/like", reels.Reels.LikeReel)
		reelRouter.POST("/:id/unlike", reels.Reels.UnlikeReel)
		reelRouter.GET("/:id", reels.Reels.GetReelByID)
		reelRouter.POST("/:id/comments", reels.Reels.CreateComment)
		reelRouter.POST("/:id/notify-views", reels.Reels.NotifyVideoView)
		reelRouter.PUT("/:id", reels.Reels.UpdateReel)
		reelRouter.DELETE("/:id", reels.Reels.DeleteReel)
		reelRouter.DELETE("/:id/:comment_id", reels.Reels.DeleteComment)
		reelRouter.GET("/:id/comments/:comment_id", reels.Reels.GetCommentByID)
		reelRouter.DELETE("/:id/comments/:comment_id", reels.Reels.DeleteComment)
	}

	reelPublishedRouter := Router.Group("reels")
	reelPublishedRouter.Use(middlewares.JwtAuthMiddleware(false))
	{
		reelPublishedRouter.GET("", reels.Reels.Lists)
		reelPublishedRouter.GET("/:id/comments", reels.Reels.ListCommentsByReelID)
	}

	// Basic Auth routes for reel details
	reelBasicAuthRouter := Router.Group("reels")
	reelBasicAuthRouter.Use(middlewares.BasicAuthMiddleware())
	{
		reelBasicAuthRouter.GET("/:id/detail", reels.Reels.GetReelByIDWithBasicAuth)
	}

	reelStatsRouter := Router.Group("reels/dashboard/stats")
	reelStatsRouter.Use(middlewares.JWTAuth())
	{
		reelStatsRouter.GET("/overview", reels.Reels.StatsVideos)
		reelStatsRouter.GET("/content", reels.Reels.GetContentMetrics)
		reelStatsRouter.GET("/growth", reels.Reels.GetGrowthMetrics)
		reelStatsRouter.GET("/timeseries", reels.Reels.GetTimeSeriesData)
		//reelStatsRouter.GET("/user-activity", reels.Reels.GetUserActivityStats)
	}

	reelCommentsRouter := Router.Group("reels/comments")
	reelCommentsRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelCommentsRouter.POST("/read", reels.Reels.MarkReelCommentNotificationsAsRead)
		reelCommentsRouter.POST("/read-all", reels.Reels.MarkAllReelNotificationsAsRead)
	}

	// User Video Report Routes
	reelReportsRouter := Router.Group("reels")
	reelReportsRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelReportsRouter.GET("/report-reasons", reels.VideoReports.ListReportReasonsForUser)
		reelReportsRouter.POST("/reports", reels.VideoReports.CreateVideoReport)
		reelReportsRouter.POST("/reports/batch", reels.VideoReports.CreateVideoReportWithReasons)
	}

	sysPublicDashboardRouter := Router.Group("reels/dashboard")
	{
		sysPublicDashboardRouter.GET("/:id/media", reels.Reels.GetReelMappedInfo)
	}

	sysDashboardRouter := Router.Group("reels/dashboard")
	sysDashboardRouter.Use(middlewares.JWTAuth())
	{
		sysDashboardRouter.GET("/:id", reels.Reels.ReelsByID)
		sysDashboardRouter.GET("/by-ids", reels.Reels.ReelsByIDs)
		sysDashboardRouter.GET("/approving-status-types", reels.Reels.GetApprovingStatusTypes)
		sysDashboardRouter.GET("", reels.Reels.ListsForDashboard)
		sysDashboardRouter.POST("", reels.Reels.CreateReelForDashboard)
		sysDashboardRouter.POST("/article", reels.Reels.CreateArticleForDashboard)
		sysDashboardRouter.POST("/approve", middlewares.RequirePermission("reels.approve"), reels.Reels.ApproveReel)
		sysDashboardRouter.POST("/reject", middlewares.RequirePermission("reels.reject"), reels.Reels.RejectReel)
		sysDashboardRouter.POST("/approve-batch", middlewares.RequirePermission("reels.approve"), reels.Reels.ApproveReels)
		sysDashboardRouter.POST("/reject-batch", middlewares.RequirePermission("reels.reject"), reels.Reels.RejectReels)
		sysDashboardRouter.POST("/publish-batch", middlewares.RequirePermission("reels.publish"), reels.Reels.PublishReelsStatus)
		sysDashboardRouter.GET("/pending", reels.Reels.GetPendingReels)
		sysDashboardRouter.POST("/article/approve", reels.Reels.ApprovingArticleStatusForDashboard)

		// Video Report Management - Report Reasons
		sysDashboardRouter.POST("/report-reasons", reels.VideoReports.CreateReportReason)
		sysDashboardRouter.GET("/report-reasons", reels.VideoReports.ListReportReasons)
		sysDashboardRouter.GET("/report-reasons/:id", reels.VideoReports.GetReportReasonByID)
		sysDashboardRouter.PUT("/report-reasons/:id", reels.VideoReports.UpdateReportReason)
		sysDashboardRouter.DELETE("/report-reasons/:id", reels.VideoReports.DeleteReportReason)

		// Video Report Management - Reported Videos
		sysDashboardRouter.GET("/reported-videos", reels.VideoReports.GetReportedVideosGrouped)
		sysDashboardRouter.GET("/reported-videos/:id/reports", reels.VideoReports.GetReportsByVideoID)
		sysDashboardRouter.PUT("/reports/reviewed", reels.VideoReports.MarkReportsAsReviewed)

		// Video Hidden Status Management
		sysDashboardRouter.PUT("/videos/:id/hidden", reels.VideoReports.UpdateVideoHiddenStatus)
		sysDashboardRouter.PUT("/videos/hidden-batch", reels.VideoReports.UpdateMultipleVideosHiddenStatus)
	}

	reelAdminRouter := Router.Group("reels/admin")
	reelAdminRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelAdminRouter.GET("", reels.Reels.AdminLists)
		reelAdminRouter.POST("", reels.Reels.CreateReelForAdmin)
		reelAdminRouter.POST("/approved-status", reels.Reels.ApprovedReelStatus)
		reelAdminRouter.GET("/:id", reels.Reels.GetReelByIDForAdmin)
		reelAdminRouter.PUT("/:id", reels.Reels.UpdateReelForAdmin)
		reelAdminRouter.DELETE("/:id", reels.Reels.DeleteReelForAdmin)
	}

	reelScheduleRouter := Router.Group("reels/dashboard/schedules")
	reelScheduleRouter.Use(middlewares.JWTAuth())
	{
		reelScheduleRouter.POST("", reels.ReelSchedules.CreateReelSchedule)
		reelScheduleRouter.POST("/batch", reels.ReelSchedules.CreateReelSchedulesBatch)
		reelScheduleRouter.POST("/imports/batch", reels.ReelSchedules.CreateReelImportsBatch)
		reelScheduleRouter.GET("", reels.ReelSchedules.ListReelSchedules)
		reelScheduleRouter.GET("/:id", reels.ReelSchedules.GetReelScheduleDetail)
		reelScheduleRouter.PUT("/:id", reels.ReelSchedules.UpdateReelSchedule)
		reelScheduleRouter.DELETE("/:id", reels.ReelSchedules.DeleteReelSchedule)
	}
}
