package peertube

import (
	"context"
	"crypto/rand"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/redis"
	"fmt"
	"math/big"
	"strings"
	"time"

	"go.uber.org/zap"
)

type IPeerTubeService interface {
	GetOrCreatePeerTubeUser(ctx context.Context, userInfo model.JwtPayloadKc) (*model.PeerTubeUserMapping, error)
	GetPeerTubeUserMapping(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error)
	ListVideos(ctx context.Context, mapping *model.PeerTubeUserMapping, params model.PeerTubeListVideosParams) (*model.PeerTubeListVideosResponse, error)

	UploadVideoPeerTube(ctx context.Context, videoFile []byte, userMapping *model.PeerTubeUserMapping, uploadReq model.PeerTubeVideoUploadRequest) (*model.VideoUploadResponse, error)
	UpdateVideoStatusInPeerTube(ctx context.Context, reelID string, privacy model.PeerTubeVideoPrivacy, token string) error
	UpdateVideoInPeerTube(ctx context.Context, reelID string, updateReq model.PeerTubeVideoUpdateRequest, userMapping *model.PeerTubeUserMapping) error
	DeleteVideoFromPeerTube(ctx context.Context, reelID string) error
}

type peerTubeService struct {
	peerTubeClient   *httpclient.PeerTubeClient
	peerTubeUserRepo repo.IPeerTubeUserRepository
}

func NewPeerTubeService(
	peerTubeClient *httpclient.PeerTubeClient,
	peerTubeUserRepo repo.IPeerTubeUserRepository,
) IPeerTubeService {
	return &peerTubeService{
		peerTubeClient:   peerTubeClient,
		peerTubeUserRepo: peerTubeUserRepo,
	}
}

func (s *peerTubeService) GetOrCreatePeerTubeUser(ctx context.Context, userInfo model.JwtPayloadKc) (*model.PeerTubeUserMapping, error) {
	existingMapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userInfo.Sub.String())
	global.Logger.Info("existingMapping", zap.Any("existingMapping", existingMapping))
	if err == nil && existingMapping != nil {
		return existingMapping, nil
	}

	password, err := generateSecurePassword(16)
	if err != nil {
		return nil, fmt.Errorf("failed to generate password: %w", err)
	}

	username := strings.Split(userInfo.Email, "@")[0] + "-" + userInfo.Sub.String()

	userReq := model.PeerTubeUserAccount{
		Username:    username,
		Email:       userInfo.Email,
		Password:    password,
		DisplayName: fmt.Sprintf("%s %s", userInfo.FamilyName, userInfo.GivenName),
	}

	global.Logger.Info("userReq", zap.Any("userReq", userReq))

	peerTubeUser, err := s.peerTubeClient.CreateUserAccount(ctx, userReq)
	if err != nil {
		fmt.Println(err, "errpeerTubeUser")
		return nil, fmt.Errorf("failed to create PeerTube user: %w", err)
	}

	channelIDs := make([]int, len(peerTubeUser.VideoChannels))
	for i, channel := range peerTubeUser.VideoChannels {
		channelIDs[i] = channel.ID
	}

	mapping := &model.PeerTubeUserMapping{
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		UserID:             userInfo.Sub.String(),
		AccountID:          peerTubeUser.Account.ID,
		PeerTubeUsername:   userInfo.Email,
		PeerTubeUserID:     peerTubeUser.Account.UserID,
		PeerTubePassword:   password,
		PeerTubeChannelIDs: channelIDs,
	}

	if err := s.peerTubeUserRepo.Create(ctx, mapping); err != nil {
		return nil, fmt.Errorf("failed to save PeerTube user mapping: %w", err)
	}

	cachedKey := s.peerTubeUserRepo.GenerateMappedUserCacheKey(userInfo.Sub.String(), "mapped_user")
	_ = redis.RedisService().Set(ctx, cachedKey, mapping, 0)

	return mapping, nil
}

func (s *peerTubeService) GetPeerTubeUserMapping(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error) {
	mapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find PeerTube user mapping: %w", err)
	}
	if mapping == nil {
		if len(userInfo) == 0 {
			return nil, fmt.Errorf("user info is required")
		}
		userMapping, err := s.GetOrCreatePeerTubeUser(ctx, userInfo[0])
		if err != nil {
			return nil, fmt.Errorf("failed to get or create PeerTube user: %w", err)
		}
		return userMapping, nil
	}
	return mapping, nil
}

func (s *peerTubeService) UploadVideoPeerTube(
	ctx context.Context,
	videoFile []byte,
	userMapping *model.PeerTubeUserMapping,
	uploadReq model.PeerTubeVideoUploadRequest,
) (*model.VideoUploadResponse, error) {
	tokenResp, err := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)
	if err != nil {
		return nil, fmt.Errorf("failed to get user token: %w", err)
	}

	uploadSession, err := s.peerTubeClient.InitiateVideoUpload(ctx, uploadReq, tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate PeerTube upload: %w", err)
	}

	contentRange := fmt.Sprintf("bytes 0-%d/%d", len(videoFile)-1, len(videoFile))
	videoResp, err := s.peerTubeClient.UploadVideoChunk(ctx, uploadSession.UploadURL, videoFile, contentRange, tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to upload video chunk: %w", err)
	}

	return videoResp, nil
}

func (s *peerTubeService) UpdateVideoStatusInPeerTube(ctx context.Context, reelID string, privacy model.PeerTubeVideoPrivacy, token string) error {
	if err := s.peerTubeClient.UpdateVideoStatus(ctx, reelID, privacy, token); err != nil {
		return fmt.Errorf("failed to update PeerTube video status: %w", err)
	}

	return nil
}

func (s *peerTubeService) UpdateVideoInPeerTube(ctx context.Context, reelID string, updateReq model.PeerTubeVideoUpdateRequest, userMapping *model.PeerTubeUserMapping) error {
	tokenResp, err := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)
	if err != nil {
		return fmt.Errorf("failed to get user token: %w", err)
	}

	if err := s.peerTubeClient.UpdateVideo(ctx, reelID, updateReq, tokenResp.AccessToken); err != nil {
		return fmt.Errorf("failed to update PeerTube video: %w", err)
	}

	return nil
}

func (s *peerTubeService) DeleteVideoFromPeerTube(ctx context.Context, reelID string) error {
	if err := s.peerTubeClient.DeleteVideo(ctx, reelID); err != nil {
		return fmt.Errorf("failed to delete PeerTube video: %w", err)
	}

	return nil
}

func (s *peerTubeService) ListVideos(ctx context.Context, mapping *model.PeerTubeUserMapping, params model.PeerTubeListVideosParams) (*model.PeerTubeListVideosResponse, error) {
	var token string
	if mapping != nil {
		tResp, err := s.peerTubeClient.GetUserToken(ctx, mapping.PeerTubeUsername, mapping.PeerTubePassword)
		if err != nil {
			return nil, fmt.Errorf("get user token: %w", err)
		}
		token = tResp.AccessToken
	}

	return s.peerTubeClient.ListVideos(ctx, params, token)
}

func generateSecurePassword(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	password := make([]byte, length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		password[i] = charset[num.Int64()]
	}
	return string(password), nil
}
