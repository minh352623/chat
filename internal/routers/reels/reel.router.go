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

	reelStatsRouter := Router.Group("reels/stats")
	reelStatsRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelStatsRouter.GET("/overview", reels.Reels.StatsVideos)
	}

	reelCommentsRouter := Router.Group("reels/comments")
	reelCommentsRouter.Use(middlewares.JwtAuthMiddleware())
	{
		reelCommentsRouter.POST("/read", reels.Reels.MarkReelCommentNotificationsAsRead)
		reelCommentsRouter.POST("/read-all", reels.Reels.MarkAllReelNotificationsAsRead)
	}

	sysDashboardUserRouter := Router.Group("reels/dashboard")
	sysDashboardUserRouter.Use(middlewares.JwtAuthMiddleware())
	{
		sysDashboardUserRouter.POST("", reels.Reels.CreateReelForDashboard)
		sysDashboardUserRouter.POST("/article", reels.Reels.CreateArticleForDashboard)
	}

	sysDashboardRouter := Router.Group("reels/dashboard")
	sysDashboardRouter.Use(middlewares.JWTAuth())
	{
		sysDashboardRouter.POST("/approve", reels.Reels.ApproveReel)
		sysDashboardRouter.POST("/reject", reels.Reels.RejectReel)
		sysDashboardRouter.POST("/approve-batch", reels.Reels.ApproveReels)
		sysDashboardRouter.POST("/reject-batch", reels.Reels.RejectReels)
		sysDashboardRouter.POST("/publish-batch", reels.Reels.PublishReelsStatus)
		sysDashboardRouter.GET("/pending", reels.Reels.GetPendingReels)
		sysDashboardRouter.POST("/article/approve", reels.Reels.ApprovingArticleStatusForDashboard)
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

	reelBasicRouter := Router.Group("reels")
	reelBasicRouter.Use(middlewares.BasicAuthMiddleware())
	{
		reelBasicRouter.POST("/by-ids", reels.Reels.ReelsByIDs)
	}
}
