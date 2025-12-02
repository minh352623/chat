package reels

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
	"ecom/internal/vo"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	IReelInfoService interface {
		GetReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, baseVisibility bson.M) (*model.ReelCursorResponse, error)
		GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, baseVisibility bson.M) (*model.ReelResponse, error)
		GetReelByIDForAdmin(ctx context.Context, reelID string, apiKey string, userID string) (*model.ReelResponse, error)
		GetReelByIDForUser(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error)
		GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams) (*model.ReelCursorResponse, error)
		GetReelsWithCursorForUser(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error)
		ListCommentsByPostID(ctx context.Context, reelID string, limit int, cursor *string, userID string, key string) (*model.ReelCommentResponse, error)
		GetReelCommentByID(ctx context.Context, reelID string, commentID int, userID string, apiKey string) (*model.ReelComment, error)
		GetMyReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error)
	}

	IReelHandlerService interface {
		CreateReel(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error)
		UpdateReel(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error)
		UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string) (*model.ReelResponse, error)
		DeleteReel(ctx context.Context, reelID string, userID string, key string) error
		DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error
		CreateReelCommentInPeerTube(ctx context.Context, videoUUID string, req *model.CreateReelCommentRequest, userID string, inReplyToID *int, apiKey string) (*model.PeerTubeComment, error)
		LikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error
		UnLikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error
		MarkCommentNotificationAsRead(ctx context.Context, commentIDs []int, userID string) error
		MarkAllReelNotificationsAsRead(ctx context.Context, reelID string, userID string) (int64, error)
		//UpdateReel()
		//DeleteReel()
	}

	IReelCacheService interface {
		CacheTotalComments(ctx context.Context, reelID string, total int64) error
		GetTotalComments(ctx context.Context, reelID string, total int64) error
		GetCachedIsLiked(ctx context.Context, reelID string, userId string, result *bool) error
		SerializePostData(data interface{}) (string, error)
		DeserializeData(data string, result interface{}) error
	}

	IReelNotificationService interface {
		SendCommentNotifications(ctx context.Context, comment *model.PeerTubeComment, reel *model.ReelResponse, key string, userID string) error
		BuildCommentNotificationPayload(comment *model.PeerTubeComment, post *model.ReelResponse, recipientID string, commenter *vo.UserDto) types.NotificationData
	}
)

var (
	localReelInfoService         IReelInfoService
	localReelHandlerService      IReelHandlerService
	localReelCacheService        IReelCacheService
	localReelNotificationService IReelNotificationService
)

func InitReelService(info IReelInfoService, handler IReelHandlerService, cache IReelCacheService, notification IReelNotificationService) {
	localReelInfoService = info
	localReelHandlerService = handler
	localReelCacheService = cache
	localReelNotificationService = notification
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
