package reels

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	IReelInfoService interface {
		GetReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, baseVisibility bson.M) (*model.ReelCursorResponse, error)
		GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, baseVisibility bson.M) (*model.ReelResponse, error)
		GetReelByIDForAdmin(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error)
		GetReelByIDForUser(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error)
		GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams) (*model.ReelCursorResponse, error)
		GetReelsWithCursorForUser(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error)
		DetailVideoFromPeerTubeByUUID(ctx context.Context, id string, userMapping model.PeerTubeUserMapping) (*model.VideoDetailsResponse, error)
	}

	IReelHandlerService interface {
		CreateReel(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error)
		UpdateReel(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error)
		UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error
		ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string) (*model.ReelResponse, error)
		DeleteReel(ctx context.Context, reelID string, userID string, key string) error
		DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error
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
)

var (
	localReelInfoService    IReelInfoService
	localReelHandlerService IReelHandlerService
	localReelCacheService   IReelCacheService
)

func InitReelService(info IReelInfoService, handler IReelHandlerService, cache IReelCacheService) {
	localReelInfoService = info
	localReelHandlerService = handler
	localReelCacheService = cache
}

func ReelInfoService() IReelInfoService {
	if localReelInfoService == nil {
		panic("IPostService not initialized")
	}
	return localReelInfoService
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
