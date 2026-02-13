package reels

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	types2 "ecom/internal/service/application/types"
	"ecom/internal/service/notification/types"
	"ecom/internal/vo"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	IReelDashboardInfoService interface {
		GetReelsWithCursorForDashboard(ctx context.Context, userID string, cursorParams model.ReelPaginationParams) (*model.ReelPaginationResponse, error)
		GetReelByIDForDashboard(ctx context.Context, reelID string, userID *string, apiKey string, approvingStatus *string) (*model.ReelResponse, error)
		StatsOverview(ctx context.Context) (*model.StatsVideos, error)
		// Enhanced dashboard stats methods
		GetContentMetrics(ctx context.Context, period string, userID string) (*model.ContentMetrics, error)
		GetGrowthMetrics(ctx context.Context, period string) (*model.GrowthMetrics, error)
		GetUserActivityStats(ctx context.Context, period string) (*model.UserActivityStats, error)
		GetTimeSeriesData(ctx context.Context, period string) ([]model.TimeSeriesDataPoint, error)
	}

	IReelDashboardHandlerService interface {
		ApprovingReelStatusForDashboard(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelResponse, *model.ApprovedReelsBaseInfo, error)
		CreateReelForDashboard(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelForDashboardArgs, apiKeys []string) (*model.ReelResponse, error)
		CreateArticle(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelForDashboardArgs, apiKey string) (*model.ReelResponse, error)
		CreateArticleForUser(ctx context.Context, owner model.JwtPayloadKc, args model.CreateArticleForUserArgs, apiKey string) (*model.ReelResponse, error)
		ApprovingArticleStatusForDashboard(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelBaseInfo, *model.ApprovedReelsBaseInfo, error)
		MergeReelPlatformsByIDs(ctx context.Context, reelIDs []string, platforms []string) error
	}

	IReelInfoService interface {
		ConvertPeerTubeCommentToCommentReply(ptComment *model.PeerTubeComment) model.ReelSimpleComment
		GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error)
		GetReelByIDForUser(ctx context.Context, reelID string, userID *string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error)
		GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelPaginationParams, userInfo model.JwtPayloadKc) (*model.ReelPaginationResponse, error)
		GetReelsWithCursorForUser(ctx context.Context, userID *string, apiKey string, cursorParams model.ReelCursorParams, userInfo *model.JwtPayloadKc) (*model.ReelCursorResponse, error)
		ListCommentsByReelID(ctx context.Context, reelID string, limit int, cursor *string, key string, userInfo *model.JwtPayloadKc) (*model.ReelCommentResponse, error)
		GetReelCommentByID(ctx context.Context, reelID string, commentID int, apiKey string, userInfo *model.JwtPayloadKc, limit int, cursor *string) (model.ReelCommentRepliesResponse, error)
		GetMyReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error)
		GetUserLikedReels(ctx context.Context, userID string, apiKey string, pagination interface{}, userInfo model.JwtPayloadKc) (interface{}, error)
		ReelsWithCursor(ctx context.Context, params model.ReelCursorParams, apiKey string, userID *string, userMapping *model.PeerTubeUserMapping) (*model.ReelCursorResponse, error)
		ReelsByIDs(ctx context.Context, ids []string) []*model.ReelResponse
		CountReelsByApprovingStatus(ctx context.Context, approvingStatus model.ReelApprovingStatus, filter bson.M) (int64, error)
	}

	IReelHandlerService interface {
		CreateReel(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error)
		UpdatePendingReel(ctx context.Context, userID string, args model.UpdateReelDTO, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error)
		UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		UpdateReelsStatus(ctx context.Context, userInfo model.JwtPayloadKc, reelIDs []string, status model.ReelStatus) error
		ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelBaseInfo, *model.ApprovedReelsBaseInfo, error)
		ApprovingReelStatusWithNotify(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelBaseInfo, error)
		DeleteReel(ctx context.Context, reelID string, userID string, key string) error
		DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error
		CreateReelCommentInPeerTube(ctx context.Context, videoUUID string, req *model.CreateReelCommentRequest, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.PeerTubeComment, error)
		DeleteReelComment(ctx context.Context, reelID string, commentID int, userID string, apiKey string, userInfo model.JwtPayloadKc) error
		LikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error
		UnLikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error
		MarkCommentNotificationAsRead(ctx context.Context, commentIDs []int, userID string) error
		MarkAllReelNotificationsAsRead(ctx context.Context, reelID string, userID string) (int64, error)
		MigratePeerTubeVideosToMongo(ctx context.Context, apiKey string) (int, int, error)
		PublishedReelForDashboard(ctx context.Context, reelID string) (*model.ReelBaseInfo, error)
		GetApiKeyFromReelTags(apps []types2.ApplicationDto, tags []string) []string
		ImportVideoWithTokenRetry(ctx context.Context, metadata model.PeerTubeImportRequest, tokenResp *model.PeerTubeTokenResponse, pc *httpclient.PeerTubeClient) (*model.PeerTubeImportResponse, error)
	}

	IReelCacheService interface {
		CacheTotalComments(ctx context.Context, reelID string, total int64) error
		GetTotalCommentsForReel(ctx context.Context, reelID string, total int64) error
		GetCachedIsLiked(ctx context.Context, reelID string, userId string, result *map[string]interface{}) error
		CachedIsLiked(ctx context.Context, reelID string, isLiked bool, userID string) error
		SerializePostData(data interface{}) (string, error)
		DeserializeData(data string, result interface{}) error
		GetTotalLikes(ctx context.Context, result *int64) error
		CacheTotalLikes(ctx context.Context, total int64) error
		GetTotalReels(ctx context.Context, result *int64) error
		CacheTotalReels(ctx context.Context, total int64) error
		GetCachedReelResponse(ctx context.Context, reelID string, result *model.ReelResponse) error
		CacheReelResponse(ctx context.Context, reelID string, response *model.ReelResponse) error
	}

	IReelNotificationService interface {
		SendCommentNotifications(ctx context.Context, comment *model.PeerTubeComment, reel *model.ReelResponse, key string, userID string) error
		BuildCommentNotificationPayload(comment *model.PeerTubeComment, post *model.ReelResponse, recipientID string, commenter *vo.UserDto) types.NotificationData
		SendApprovedReelNotification(ctx context.Context, reel *model.ReelBaseInfo, key string, approveRes model.ApprovedReelsBaseInfo, userInfo model.JwtPayloadKc) error
		BuildApproveNotificationPayload(approve *model.ApprovedReelsBaseInfo, post *model.ReelBaseInfo, recipientID string, approver *vo.UserDto) types.NotificationData
	}

	IReelScheduleService interface {
		CreateSchedule(ctx context.Context, userID string, args model.CreateReelScheduleArgs) (*model.ReelBaseInfo, *model.ReelSchedule, error)
		CreateSchedulesBatch(ctx context.Context, userInfo model.JwtPayloadKc, args model.CreateReelSchedulesBatchArgs) (*model.CreateReelSchedulesBatchResponse, error)
		CreateReelImportsBatch(ctx context.Context, userID string, args model.CreateReelImportsBatchArgs) (*model.CreateReelImportsBatchResponse, error)
		UpdateSchedule(ctx context.Context, userID string, scheduleID string, args model.UpdateReelScheduleArgs) (*model.ReelSchedule, error)
		DeleteSchedule(ctx context.Context, userID string, scheduleID string) error
		ListSchedules(ctx context.Context, params model.ReelSchedulePaginationParams) (*model.ReelSchedulePaginationResponse, error)
		GetScheduleDetail(ctx context.Context, scheduleID string) (*model.ReelSchedule, error)
		StartScheduleCronjob() error
		CreateReelFromImport(ctx context.Context, importSchedule model.ReelSchedule, token string) error
	}
)

var (
	localReelInfoService             IReelInfoService
	localReelHandlerService          IReelHandlerService
	localReelCacheService            IReelCacheService
	localReelNotificationService     IReelNotificationService
	localReelScheduleService         IReelScheduleService
	localReelDashboardInfoService    IReelDashboardInfoService
	localReelDashboardHandlerService IReelDashboardHandlerService
)

func InitReelService(info IReelInfoService, handler IReelHandlerService, cache IReelCacheService, notification IReelNotificationService, schedule IReelScheduleService, dashboardInfo IReelDashboardInfoService, dashboardHandler IReelDashboardHandlerService) {
	localReelInfoService = info
	localReelHandlerService = handler
	localReelCacheService = cache
	localReelNotificationService = notification
	localReelScheduleService = schedule
	localReelDashboardInfoService = dashboardInfo
	localReelDashboardHandlerService = dashboardHandler
}

func ReelInfoService() IReelInfoService {
	if localReelInfoService == nil {
		panic("IPostService not initialized")
	}
	return localReelInfoService
}

func ReelNotificationService() IReelNotificationService {
	if localReelNotificationService == nil {
		panic("IPostService not initialized")
	}
	return localReelNotificationService
}

func ReelHandlerService() IReelHandlerService {
	if localReelHandlerService == nil {
		panic("IPostService not initialized")
	}
	return localReelHandlerService
}

func ReelCacheService() IReelCacheService {
	if localReelCacheService == nil {
		panic("IPostService not initialized")
	}
	return localReelCacheService
}

func ReelScheduleService() IReelScheduleService {
	if localReelScheduleService == nil {
		panic("IReelScheduleService not initialized")
	}
	return localReelScheduleService
}

func ReelDashboardInfoService() IReelDashboardInfoService {
	if localReelDashboardInfoService == nil {
		panic("IReelDashboardInfoService not initialized")
	}
	return localReelDashboardInfoService
}

func ReelDashboardHandlerService() IReelDashboardHandlerService {
	if localReelDashboardHandlerService == nil {
		panic("IReelDashboardHandlerService not initialized")
	}
	return localReelDashboardHandlerService
}
