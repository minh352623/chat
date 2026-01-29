package impl

import (
	"context"
	"crypto/rand"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/peertube"
	"ecom/internal/service/redis"
	searchHistory "ecom/internal/service/search"
	"ecom/internal/utils"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

type peerTubeService struct {
	peerTubeClient   *httpclient.PeerTubeClient
	peerTubeUserRepo repo.IPeerTubeUserRepository
}

func NewPeerTubeService(
	peerTubeClient *httpclient.PeerTubeClient,
	peerTubeUserRepo repo.IPeerTubeUserRepository,
) peertube.IPeerTubeService {
	return &peerTubeService{
		peerTubeClient:   peerTubeClient,
		peerTubeUserRepo: peerTubeUserRepo,
	}
}

func (s *peerTubeService) NotifyVideoView(ctx context.Context, videoID string, currentTime int64, userMapping *model.PeerTubeUserMapping, sessionId string) error {
	var token string

	if userMapping != nil {
		tokenResp, err := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
		if err != nil {
			return fmt.Errorf("failed to get user token: %w", err)
		}
		token = tokenResp.AccessToken
	}

	if err := s.peerTubeClient.NotifyVideoView(ctx, videoID, currentTime, token, sessionId); err != nil {
		return fmt.Errorf("failed to notify video view: %w", err)
	}

	return nil
}

func (s *peerTubeService) FindUsersMapping(ctx context.Context, accountIDs []int) ([]model.PeerTubeUserMapping, error) {
	return s.peerTubeUserRepo.FindByUsersIDs(ctx, accountIDs)
}

func (s *peerTubeService) FindUserMappingByAccountID(ctx context.Context, accountID int) (*model.PeerTubeUserMapping, error) {
	return s.peerTubeUserRepo.FindByAccountID(ctx, accountID)
}

func (s *peerTubeService) GetOrCreatePeerTubeUser(ctx context.Context, userInfo model.JwtPayloadKc) (*model.PeerTubeUserMapping, error) {
	var (
		username     string
		userReq      model.PeerTubeUserAccount
		peerTubeUser *model.PeerTubeUserByUserIDResponse
		err          error
	)
	existingMapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userInfo.Sub.String())

	if err == nil && existingMapping != nil {
		pc := httpclient.NewPeerTubeClient()
		candidates := make([]string, 0, 3)
		if existingMapping.PeerTubeUsername != "" {
			if strings.Contains(existingMapping.PeerTubeUsername, "@") {
				candidates = append(candidates, strings.Split(existingMapping.PeerTubeUsername, "@")[0])
			} else {
				candidates = append(candidates, existingMapping.PeerTubeUsername)
			}
		}
		candidates = append(candidates, utils.GenUsernameFromSsoID(existingMapping.UserID))

		fixedUsername := ""
		for _, cand := range candidates {
			if cand == "" {
				continue
			}
			if _, tokenErr := pc.RequestUserToken(ctx, cand, existingMapping.PeerTubePassword); tokenErr == nil {
				fixedUsername = cand
				break
			}
		}
		if strings.Contains(fixedUsername, "@") {
			fixedUsername = strings.Split(fixedUsername, "@")[0]
		}

		if fixedUsername != "" && fixedUsername != existingMapping.PeerTubeUsername {
			existingMapping.PeerTubeUsername = fixedUsername
			existingMapping.UpdatedAt = time.Now()
			if err := s.peerTubeUserRepo.Update(ctx, existingMapping); err != nil {
				return nil, fmt.Errorf("failed to update PeerTube user mapping: %w", err)
			}
			cachedKey := s.peerTubeUserRepo.GenerateMappedUserCacheKey(userInfo.Sub.String(), "mapped_user")
			_ = redis.RedisService().Set(ctx, cachedKey, existingMapping, 0)
		}

		if fixedUsername == "" {
			return nil, fmt.Errorf("failed to validate peertube username for user_id %s", existingMapping.UserID)
		}

		return existingMapping, nil
	}

	password, err := generateSecurePassword(16)
	if err != nil {
		return nil, fmt.Errorf("failed to generate password: %w", err)
	}

	username = strings.Split(userInfo.Email, "@")[0]
	userReq = model.PeerTubeUserAccount{
		Username:    username,
		Email:       userInfo.Email,
		Password:    password,
		DisplayName: fmt.Sprintf("%s %s", userInfo.FamilyName, userInfo.GivenName),
	}

	peerTubeUser, err = s.peerTubeClient.CreateUserAccount(ctx, userReq)
	if err != nil {
		username = utils.GenUsernameFromSsoID(userInfo.Sub.String())
		userReq.Username = username
		userReq.Email = fmt.Sprintf("%s%s", global.Config.Server.Mode, userInfo.Email)
		peerTubeUser, err = s.peerTubeClient.CreateUserAccount(ctx, userReq)
		fmt.Printf("Retry create with new username %s", userReq.Username)
		if err != nil {
			return nil, fmt.Errorf("failed to create PeerTube %s after retry: %w", userReq.Username, err)
		}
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
		PeerTubeUsername:   username,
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

func (s *peerTubeService) GetOrCreatePeerTubeUserForDashboard(ctx context.Context, userInfo model.JwtPayloadKc, role int) (*model.PeerTubeUserMapping, error) {
	var (
		username     string
		userReq      model.PeerTubeUserAccount
		peerTubeUser *model.PeerTubeUserByUserIDResponse
		err          error
	)
	existingMapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userInfo.Sub.String())
	userReq.Role = role

	if err == nil && existingMapping != nil {
		pc := httpclient.NewPeerTubeClient()
		candidates := make([]string, 0, 3)
		if existingMapping.PeerTubeUsername != "" {
			if strings.Contains(existingMapping.PeerTubeUsername, "@") {
				candidates = append(candidates, strings.Split(existingMapping.PeerTubeUsername, "@")[0])
			} else {
				candidates = append(candidates, existingMapping.PeerTubeUsername)
			}
		}
		candidates = append(candidates, utils.GenUsernameFromSsoID(existingMapping.UserID))

		fixedUsername := ""
		for _, cand := range candidates {
			if cand == "" {
				continue
			}
			if _, tokenErr := pc.RequestUserToken(ctx, cand, existingMapping.PeerTubePassword); tokenErr == nil {
				fixedUsername = cand
				break
			}
		}
		if strings.Contains(fixedUsername, "@") {
			fixedUsername = strings.Split(fixedUsername, "@")[0]
		}

		if fixedUsername != "" && fixedUsername != existingMapping.PeerTubeUsername {
			existingMapping.PeerTubeUsername = fixedUsername
			existingMapping.UpdatedAt = time.Now()
			if err := s.peerTubeUserRepo.Update(ctx, existingMapping); err != nil {
				return nil, fmt.Errorf("failed to update PeerTube user mapping: %w", err)
			}
			cachedKey := s.peerTubeUserRepo.GenerateMappedUserCacheKey(userInfo.Sub.String(), "mapped_user")
			_ = redis.RedisService().Set(ctx, cachedKey, existingMapping, 0)
		}

		if fixedUsername == "" {
			return nil, fmt.Errorf("failed to validate peertube username for user_id %s", existingMapping.UserID)
		}

		return existingMapping, nil
	}

	password, err := generateSecurePassword(16)
	if err != nil {
		return nil, fmt.Errorf("failed to generate password: %w", err)
	}

	username = strings.Split(userInfo.Email, "@")[0]
	userReq = model.PeerTubeUserAccount{
		Username:    username,
		Email:       userInfo.Email,
		Password:    password,
		DisplayName: fmt.Sprintf("%s %s", userInfo.FamilyName, userInfo.GivenName),
		Role:        role,
	}

	peerTubeUser, err = s.peerTubeClient.CreateUserAccountByAdmin(ctx, userReq, role)
	if err != nil {
		username = utils.GenUsernameFromSsoID(userInfo.Sub.String())
		userReq.Username = username
		userReq.Email = fmt.Sprintf("%s%s", global.Config.Server.Mode, userInfo.Email)
		peerTubeUser, err = s.peerTubeClient.CreateUserAccountByAdmin(ctx, userReq, role)
		fmt.Printf("Retry create with new username %s", userReq.Username)
		if err != nil {
			return nil, fmt.Errorf("failed to create PeerTube %s after retry: %w", userReq.Username, err)
		}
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
		PeerTubeUsername:   username,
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

func (s *peerTubeService) GetPeerTubeUserMappingForAdmin(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error) {
	mapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find PeerTube user mapping: %w", err)
	}
	if mapping == nil {
		if len(userInfo) == 0 {
			return nil, fmt.Errorf("user info is required")
		}
		mapping, err = s.GetOrCreatePeerTubeUser(ctx, userInfo[0])
		if err != nil {
			return nil, fmt.Errorf("failed to get or create PeerTube user: %w", err)
		}
	}

	if mapping.Role != "admin" {
		err = httpclient.NewPeerTubeClient().UpdateUser(ctx, mapping.PeerTubeUserID, model.UpdateUserRequest{Role: 0}, *mapping)
		if err != nil {
			return nil, err
		}

		mapping.Role = "admin"
		if err := s.peerTubeUserRepo.Update(ctx, mapping); err != nil {
			return nil, fmt.Errorf("failed to update PeerTube user mapping: %w", err)
		}
	}

	return mapping, nil
}

func (s *peerTubeService) GetPeerTubeUserMapping(ctx context.Context, userID string, userInfo ...model.JwtPayloadKc) (*model.PeerTubeUserMapping, error) {
	mapping, err := s.peerTubeUserRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find PeerTube user mapping IN DB: %w", err)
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

func (s *peerTubeService) WaitForVideoReady(ctx context.Context, videoUUID, token string) (*model.VideoDetailsResponse, error) {
	const maxRetries = 30
	const retryInterval = 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		details, err := httpclient.NewPeerTubeClient().GetVideoDetails(ctx, videoUUID, token)
		if err != nil {
			return nil, fmt.Errorf("failed to get video details: %w", err)
		}

		if details.State.ID == 1 && details.PlaylistURL != "" {
			details.PlaylistURL = strings.ReplaceAll(details.PlaylistURL, "/private", "")
			return details, nil
		}

		time.Sleep(retryInterval)
	}

	return nil, fmt.Errorf("video processing timed out")
}

func (s *peerTubeService) UploadVideoPeerTube(
	ctx context.Context,
	videoFile []byte,
	userMapping *model.PeerTubeUserMapping,
	uploadReq model.PeerTubeVideoUploadRequest,
) (*model.VideoUploadResponse, error) {
	tokenResp, err := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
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

	videoDetails, err := s.WaitForVideoReady(ctx, videoResp.Video.UUID, tokenResp.AccessToken)

	if err != nil {
		return nil, fmt.Errorf("failed to wait for video ready: %w", err)
	}

	videoResp.Details = videoDetails

	return videoResp, nil
}

func (s *peerTubeService) UpdateVideoStatusInPeerTube(ctx context.Context, reelID string, privacy model.PeerTubeVideoPrivacy, token string) error {
	if err := s.peerTubeClient.UpdateVideoStatus(ctx, reelID, privacy, token); err != nil {
		return fmt.Errorf("failed to update PeerTube video status: %w", err)
	}

	return nil
}

func (s *peerTubeService) UpdateVideoInPeerTube(ctx context.Context, reelID string, updateReq model.PeerTubeVideoUpdateRequest, userMapping *model.PeerTubeUserMapping) error {
	tokenResp, err := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user token: %w", err)
	}

	if err := s.peerTubeClient.UpdateVideoMultipart(ctx, reelID, updateReq, tokenResp.AccessToken); err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "PeerTube API error (401)") || strings.Contains(errStr, "invalid_token") || strings.Contains(errStr, "Token is invalid") {
			_ = s.peerTubeClient.ClearUserTokenCache(ctx, userMapping.UserID)
			freshTokenResp, tokenErr := s.peerTubeClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
			if tokenErr != nil {
				return fmt.Errorf("get user token: %w", tokenErr)
			}
			if err := s.peerTubeClient.UpdateVideoMultipart(ctx, reelID, updateReq, freshTokenResp.AccessToken); err != nil {
				return fmt.Errorf("failed to update PeerTube video: %w", err)
			}
		} else {
			return err
		}

	}

	return nil
}

func (s *peerTubeService) DeleteVideoFromPeerTube(ctx context.Context, reelID string) error {
	if err := s.peerTubeClient.DeleteVideo(ctx, reelID); err != nil {
		return fmt.Errorf("failed to delete PeerTube video: %w", err)
	}

	return nil
}

func (s *peerTubeService) ListVideos(ctx context.Context, mapping *model.PeerTubeUserMapping, params model.PeerTubeListVideosParams, apiKey string) (*model.PeerTubeListVideosResponse, error) {
	userName := ""
	if mapping != nil {
		userName = strings.Split(mapping.PeerTubeUsername, "@")[0]
	}
	var (
		wg              sync.WaitGroup
		tResp           *model.PeerTubeTokenResponse
		err             error
		applicationInfo *types.ApplicationDto
		token           *string
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		if mapping != nil {
			tResp, err = s.peerTubeClient.GetUserToken(ctx, userName, mapping.PeerTubePassword, mapping.UserID)
			fmt.Println(err, "GetUserToken", userName, mapping.PeerTubePassword, mapping.UserID)
		} else {
			tResp, err = s.peerTubeClient.GetAdminToken(ctx)
		}
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, fmt.Errorf("get user token: %w", err)
	}

	if (mapping != nil || params.Username != nil) && tResp != nil {
		token = &tResp.AccessToken
		fmt.Println(token, userName, applicationInfo.Slug, tResp.AccessToken)
	}

	//params.Tags = append(params.Tags, fmt.Sprintf("#%s", applicationInfo.Slug))
	if params.Search != nil && *params.Search != "" {
		go func(searchTerm string, userID string, appName string, apiKey string) {
			bgCtx := context.Background()
			_ = searchHistory.SearchHistoryService().SearchWithRecommendations(
				bgCtx,
				userID,
				searchTerm,
				model.ReelSearchHistoryType,
				map[string]interface{}{
					"application": appName,
					"api_key":     apiKey,
				},
				apiKey,
			)
		}(*params.Search, mapping.UserID, applicationInfo.Name, apiKey)
	}

	out, listErr := s.peerTubeClient.ListVideos(ctx, params, token)
	if listErr == nil {
		return out, nil
	}

	if mapping != nil && token != nil {
		errStr := listErr.Error()
		if strings.Contains(errStr, "PeerTube API error (401)") || strings.Contains(errStr, "invalid_token") || strings.Contains(errStr, "Token is invalid") {
			_ = s.peerTubeClient.ClearUserTokenCache(ctx, mapping.UserID)
			freshTokenResp, tokenErr := s.peerTubeClient.GetUserToken(ctx, userName, mapping.PeerTubePassword, mapping.UserID)
			if tokenErr != nil {
				return nil, fmt.Errorf("get user token: %w", tokenErr)
			}
			token = &freshTokenResp.AccessToken
			return s.peerTubeClient.ListVideos(ctx, params, token)
		}
	}

	return nil, listErr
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

func (s *peerTubeService) ImportVideoByURL(ctx context.Context, req model.PeerTubeImportRequest, token string) (*model.PeerTubeImportResponse, error) {
	response, err := s.peerTubeClient.ImportVideoByURL(ctx, req, token)
	if err != nil {
		return nil, fmt.Errorf("failed to import video: %w", err)
	}

	return response, nil
}
