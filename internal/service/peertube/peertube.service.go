package peertube

import (
	"context"
	"ecom/internal/model"
)

type IPeerTubeService interface {
	GetOrCreatePeerTubeUser(ctx context.Context, userInfo model.JwtPayloadKc) (*model.PeerTubeUserMapping, error)
	GetPeerTubeUserMapping(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error)
	ListVideos(ctx context.Context, mapping *model.PeerTubeUserMapping, params model.PeerTubeListVideosParams, apiKey string) (*model.PeerTubeListVideosResponse, error)
	FindUsersMapping(ctx context.Context, accountIDs []int) ([]model.PeerTubeUserMapping, error)
	FindUserMappingByAccountID(ctx context.Context, accountID int) (*model.PeerTubeUserMapping, error)
	GetPeerTubeUserMappingForAdmin(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error)
	NotifyVideoView(ctx context.Context, videoID string, currentTime int64, userMapping *model.PeerTubeUserMapping, sessionId string) error
	UploadVideoPeerTube(ctx context.Context, videoFile []byte, userMapping *model.PeerTubeUserMapping, uploadReq model.PeerTubeVideoUploadRequest) (*model.VideoUploadResponse, error)
	UpdateVideoStatusInPeerTube(ctx context.Context, reelID string, privacy model.PeerTubeVideoPrivacy, token string) error
	UpdateVideoInPeerTube(ctx context.Context, reelID string, updateReq model.PeerTubeVideoUpdateRequest, userMapping *model.PeerTubeUserMapping) error
	DeleteVideoFromPeerTube(ctx context.Context, reelID string) error
	ImportVideoByURL(ctx context.Context, req model.PeerTubeImportRequest, token string) (*model.PeerTubeImportResponse, error)
	WaitForVideoReady(ctx context.Context, videoUUID, token string) (*model.VideoDetailsResponse, error)
	GetOrCreatePeerTubeUserForDashboard(ctx context.Context, userInfo model.JwtPayloadKc, role int) (*model.PeerTubeUserMapping, error)
}

var (
	localPeerTubeService IPeerTubeService
)

func InitPeerTubeService(svc IPeerTubeService) {
	localPeerTubeService = svc
}

func PeerTubeService() IPeerTubeService {
	if localPeerTubeService == nil {
		panic("PeerTubeService not initialized")
	}
	return localPeerTubeService
}
