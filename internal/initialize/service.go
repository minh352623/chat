package initialize

import (
	"ecom/internal/service/subscriber"
	"log/slog"

	"ecom/global"
	"ecom/internal/cronjob"
	"ecom/internal/httpclient"
	"ecom/internal/mapper"
	"ecom/internal/repo"
	"ecom/internal/service/activities"
	activitiesImpl "ecom/internal/service/activities/impl"
	"ecom/internal/service/application"
	"ecom/internal/service/cache_refresh_trigger"
	"ecom/internal/service/categories"
	"ecom/internal/service/channel"
	channelImpl "ecom/internal/service/channel/impl"
	"ecom/internal/service/chat"
	"ecom/internal/service/chat/impl"
	"ecom/internal/service/comment"
	commentImpl "ecom/internal/service/comment/impl"
	"ecom/internal/service/logs"
	logsImpl "ecom/internal/service/logs/impl"
	"ecom/internal/service/nats"
	natsImpl "ecom/internal/service/nats/impl"
	"ecom/internal/service/notification"
	notificationImpl "ecom/internal/service/notification/impl"
	"ecom/internal/service/peertube"
	impl2 "ecom/internal/service/peertube/impl"
	"ecom/internal/service/post"
	postImpl "ecom/internal/service/post/impl"
	"ecom/internal/service/r2"
	"ecom/internal/service/recommendation"
	"ecom/internal/service/redis"
	redisImpl "ecom/internal/service/redis/impl"
	"ecom/internal/service/reels"
	searchHistory "ecom/internal/service/search"
	"ecom/internal/service/user"
	userImpl "ecom/internal/service/user/impl"
	"ecom/internal/service/web3_storage"
	implWeb3Storage "ecom/internal/service/web3_storage/impl"

	"go.uber.org/zap"

	applicationImpl "ecom/internal/service/application/impl"
	cache_refresh_triggerImpl "ecom/internal/service/cache_refresh_trigger/impl"

	reelImpl "ecom/internal/service/reels/impl"
	searchHistoryImpl "ecom/internal/service/search/impl"

	implR2 "ecom/internal/service/r2/impl"
	recommendationImpl "ecom/internal/service/recommendation/impl"

	"ecom/internal/service/crawler"
	crawlerImpl "ecom/internal/service/crawler/impl"

	userRmdImpl "ecom/internal/service/subscriber/impl"

	categoryImpl "ecom/internal/service/categories/impl"
	"ecom/internal/service/permissions"
	permissionImpl "ecom/internal/service/permissions/impl"
	"ecom/internal/service/playlists"
	playlistImpl "ecom/internal/service/playlists/impl"
	"ecom/internal/service/roles"
	roleImpl "ecom/internal/service/roles/impl"
)

func InitServiceInterface() {
	cronService := cronjob.NewCronjobService()
	cronService.Start()
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	redis.InitRedisService(redisImpl.NewRedisServiceImpl(global.Rdb))
	cmsClient := httpclient.NewCmsClient()

	web3StorageClient := httpclient.NewWeb3StorageClient()
	r2.InitR2Service(implR2.NewR2Service())

	chatRoomRepo := repo.NewChatRoomRepository(db)
	channelRepo := repo.NewChannelRepository(db)
	messageRepo := repo.NewMessageRepository(db)
	chatRoomUserRepo := repo.NewChatRoomUserRepository(db)
	chatRoomInviteRepo := repo.NewChatRoomInviteRepository(db)
	logsRepo := repo.NewLogsRepository(db)
	commentRepo := repo.NewCommentRepo(db)
	commentTreeRepo := repo.NewCommentTreeRepository(db)
	postRepo := repo.NewPostRepo(db, commentRepo)
	activitiesRepo := repo.NewActivityRepository(db, postRepo, chatRoomUserRepo)
	notificationRepo := repo.NewNotificationRepositoryImpl(db)
	reportRepo := repo.NewReportMessageRepository(db)
	userRepo := repo.NewUserRepository(db)
	reelRepo := repo.NewReelRepo(db, userRepo, redis.RedisService())
	peerTubeRepo := impl2.NewPeerTubeService(httpclient.NewPeerTubeClient(), repo.NewPeerTubeUserRepository(db))
	reelNotificationService := reelImpl.NewNotificationImpl(reelRepo, peerTubeRepo)
	searchHistoryRepo := repo.NewSearchHistoryRepository(db)

	newKeywordStatsRepo := repo.NewKeywordStatsRepository(db)
	newKeywordRelationRepo := repo.NewKeywordRelationRepository(db)
	newUserProfileRepo := repo.NewUserProfileRepository(db)
	newSimilarityMatrixRepo := repo.NewSimilarityMatrixRepository(db)
	newSearchHistoryRepo := repo.NewSearchHistoryRepository(db)
	newUserRmdRepo := repo.NewSubscriberRepositoryImpl(db)

	reelsMapper := mapper.NewReelsMapper()
	playlistMapper := mapper.NewPlaylistMapper()

	iApplicationInfo := applicationImpl.NewApplicationInfoImpl(cmsClient)
	iUserRMD := userRmdImpl.NewSubscriberServiceImpl(newUserRmdRepo)

	application.InitApplicationInfo(iApplicationInfo)
	application.InitStatusService(applicationImpl.NewStatusServiceImpl(cmsClient))

	chat.InitChatInfo(impl.NewChatInfoImplService(chatRoomRepo, messageRepo, chatRoomUserRepo))
	chat.InitChatHandle(impl.NewChatHandleImpl(messageRepo, chatRoomRepo))
	chat.InitChatRoomUserService(impl.NewChatRoomUserImplService(chatRoomUserRepo, chatRoomRepo))

	notification.InitNotificationHandler(notificationImpl.NewNotificationHandlerImpl(cronService, db))
	notification.InitNotificationService(notificationImpl.NewNotificationServiceImpl(notificationRepo, commentRepo))

	nats.InitNatsService(natsImpl.NewNatsImpl())

	user.InitUserService(userImpl.NewUserImplService(iApplicationInfo, slog.Default()))
	user.InitUserHandler(userImpl.NewUserImplHandler())
	user.InitAccountHandler(userImpl.NewTokenImplHandler(userRepo, slog.Default()))

	channel.InitChannelService(channelImpl.NewChannelImplService(channelRepo))

	logs.InitLogService(logsImpl.NewLogImplService(logsRepo))

	post.InitPostService(postImpl.NewPostServiceImpl(postRepo, commentRepo))
	post.InitPostCacheService(postImpl.NewPostCacheService(redis.RedisService()))
	post.InitPostNotificationService(postImpl.NewPostNotificationImpl(postRepo))

	comment.InitCommentService(commentImpl.NewCommentService(commentRepo, postRepo, commentTreeRepo))
	comment.InitCommentNotificationService(commentImpl.NewCommentNotificationImpl(commentRepo, postRepo))

	web3_storage.InitWeb3StorageService(implWeb3Storage.NewWeb3StorageServiceImpl(web3StorageClient))
	activities.InitActivityService(activitiesImpl.NewActivityService(activitiesRepo))

	cache_refresh_trigger.InitCacheRefreshTrigger(cache_refresh_triggerImpl.NewCacheRefreshTriggerImpl())
	peertube.InitPeerTubeService(impl2.NewPeerTubeService(httpclient.NewPeerTubeClient(), repo.NewPeerTubeUserRepository(db)))

	searchHistory.InitSearchHistory(searchHistoryImpl.NewSearchHistoryService(searchHistoryRepo))

	reelScheduleService := reelImpl.NewReelScheduleServiceImpl(reelRepo, cronService, peerTubeRepo)
	if err := reelScheduleService.StartScheduleCronjob(); err != nil {
		global.Logger.Error("Failed to start reel schedule cronjob", zap.Error(err))
	}

	videoReportRepo := repo.NewVideoReportRepository(db)
	iReelInfoService := reelImpl.NewReelInfoServiceImpl(reelRepo, userRepo, videoReportRepo, peerTubeRepo, reelsMapper)
	iReelHandlerService := reelImpl.NewReelHandlerServiceImpl(reelRepo, peerTubeRepo, userRepo, reelsMapper)
	iReelCacheService := reelImpl.NewReelCacheService(redis.RedisService())
	iReelDashboardService := reelImpl.NewReelDashboardInfoServiceImpl(reelRepo, userRepo, videoReportRepo, peerTubeRepo, reelsMapper)
	iReelDashboardHandler := reelImpl.NewReelDashboardHandlerServiceImpl(reelRepo, peerTubeRepo, userRepo, reelsMapper)
	reels.InitReelService(iReelInfoService, iReelHandlerService, iReelCacheService, reelNotificationService, reelScheduleService, iReelDashboardService, iReelDashboardHandler)

	// Initialize Video Report Service
	reels.InitVideoReportService(reelImpl.NewVideoReportServiceImpl(videoReportRepo, reelRepo))

	cbfService := recommendationImpl.NewCBFService(newKeywordStatsRepo, newKeywordRelationRepo, newSimilarityMatrixRepo)
	cfService := recommendationImpl.NewCFService(newKeywordStatsRepo, newKeywordRelationRepo, newUserProfileRepo, newSearchHistoryRepo)
	keywordLoggingService := recommendationImpl.NewKeywordLoggingService(newSearchHistoryRepo, newKeywordStatsRepo, newUserProfileRepo, cbfService, cfService)

	recommendation.InitRecommendationService(
		cbfService,
		cfService,
		keywordLoggingService,
		recommendationImpl.NewRecommendationRankingService(cbfService, cfService, newKeywordStatsRepo, newUserProfileRepo, searchHistoryRepo),
	)

	// Initialize crawler service
	crawler.InitCrawlerService(crawlerImpl.NewCrawlerService(reelRepo))

	categories.InitCategoryInfo(categoryImpl.NewCategoryInfoImpl(cmsClient))

	// Initialize playlist service
	playlistRepo := repo.NewPlaylistRepository(db)
	playlists.InitPlaylistService(playlistImpl.NewPlaylistImplService(playlistRepo, user.UserService(), playlistMapper, slog.Default()))

	chat.InitGroupChatService(impl.NewGroupChatServiceImpl(chatRoomRepo, chatRoomUserRepo, chatRoomInviteRepo, iApplicationInfo, global.Config.Service.GatewayUrl))

	permissionRepo := repo.NewPermissionRepository(db)
	roleRepo := repo.NewRoleRepository(db)
	permissions.InitPermissionService(permissionImpl.NewPermissionImplService(permissionRepo))
	roles.InitRoleService(roleImpl.NewRoleImplService(roleRepo))

	chat.InitReportService(impl.NewReportServiceImpl(reportRepo))
	subscriber.InitSubscriberService(iUserRMD)
}
