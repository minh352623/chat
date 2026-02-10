package initialize

import (
	"ecom/docs"
	"ecom/global"
	"ecom/internal/routers"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter() *gin.Engine {
	var r *gin.Engine

	docs.SwaggerInfo.Title = "Swagger Chat"
	docs.SwaggerInfo.Description = "This is a sample server Chat."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.BasePath = "/api/v1"

	if global.Config.Server.Mode == "dev" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
		r = gin.Default()
	} else {
		gin.SetMode(gin.ReleaseMode)
		r = gin.New()
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// middleware
	chatRoomRouter := routers.RouterGroupApp.ChatRoomRouterGroup
	messagesRouter := routers.RouterGroupApp.MessagesRouterGroup
	contactsRouter := routers.RouterGroupApp.ContactsRouterGroup
	logsRouter := routers.RouterGroupApp.LogsRouterGroup
	postRouter := routers.RouterGroupApp.PostRouterGroup
	commentRouter := routers.RouterGroupApp.CommentRouterGroup
	userRouter := routers.RouterGroupApp.UserRouterGroup
	activitiesRouter := routers.RouterGroupApp.ActivitiesRouterGroup
	notificationRouter := routers.RouterGroupApp.NotificationRouterGroup
	settingRouter := routers.RouterGroupApp.SettingRouterGroup
	reelRouter := routers.RouterGroupApp.ReelRouterGroup
	playlistRouter := routers.RouterGroupApp.PlaylistRouterGroup
	searchRouter := routers.RouterGroupApp.SearchRouterGroup
	recommendationRouter := routers.RouterGroupApp.RecommendationRouterGroup
	crawlerRouter := routers.RouterGroupApp.CrawlerRouterGroup
	applicationRouter := routers.RouterGroupApp.ApplicationRouterGroup
	categoryRouter := routers.RouterGroupApp.CategoryRouterGroup
	groupChatRouter := routers.RouterGroupApp.GroupChatRouterGroup
	systemRouter := routers.RouterGroupApp.SystemRouterGroup
	reportRouter := routers.RouterGroupApp.ReportRouterGroup
	userRecommendationRouter := routers.RouterGroupApp.ViewerStatsRouterGroup
	MainGroup := r.Group("api/v1")
	{
		MainGroup.GET("checkStatus", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{"message": "ok"})
		})
	}
	{
		chatRoomRouter.InitChatRoomRouter(MainGroup)
		messagesRouter.InitMessagesRouter(MainGroup)
		contactsRouter.InitContactsRouter(MainGroup)
		logsRouter.InitLogsRouter(MainGroup)
		postRouter.InitPostRouter(MainGroup)
		commentRouter.InitCommentRouter(MainGroup)
		userRouter.InitUserRouter(MainGroup)
		activitiesRouter.InitActivitiesRouter(MainGroup)
		notificationRouter.InitNotificationRouter(MainGroup)
		settingRouter.InitSettingRouter(MainGroup)
		reelRouter.InitReelRouter(MainGroup)
		playlistRouter.InitPlaylistRouter(MainGroup)
		searchRouter.InitSearchHistoryRoutes(MainGroup)
		recommendationRouter.InitRecommendationRoutes(MainGroup)
		crawlerRouter.InitCrawlerRouter(MainGroup)
		applicationRouter.InitApplicationRouter(MainGroup)
		categoryRouter.InitCategoryRouter(MainGroup)
		groupChatRouter.InitGroupChatRouter(MainGroup)
		systemRouter.InitSystemRouter(MainGroup)
		reportRouter.InitReportRouter(MainGroup)
		userRecommendationRouter.InitUserRecommendationRouter(MainGroup)
		messagesRouter.InitReportRouter(MainGroup)
	}

	return r
}
