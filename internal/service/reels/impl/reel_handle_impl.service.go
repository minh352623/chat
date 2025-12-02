package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/peertube"
	"ecom/internal/service/reels"
	"ecom/internal/utils"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type reelHandlerServiceImpl struct {
	reelRepo        repo.IReelRepository
	peerTubeService peertube.IPeerTubeService
}

func NewReelHandlerServiceImpl(
	reelRepo repo.IReelRepository,
	peerTubeService peertube.IPeerTubeService,
) reels.IReelHandlerService {
	return &reelHandlerServiceImpl{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
	}
}

func (reel *reelHandlerServiceImpl) UnLikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, userInfo)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	pc := httpclient.NewPeerTubeClient()
	tokenResp, err := pc.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	err = pc.RatingVideo(ctx, reelID, false, tokenResp.AccessToken)
	if err != nil {
		return err
	}

	return nil
}

func (reel *reelHandlerServiceImpl) LikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, userInfo)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	pc := httpclient.NewPeerTubeClient()
	tokenResp, err := pc.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	err = pc.RatingVideo(ctx, reelID, true, tokenResp.AccessToken)
	if err != nil {
		return err
	}

	return nil
}

func (reel *reelHandlerServiceImpl) UnlikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, userInfo)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	pc := httpclient.NewPeerTubeClient()
	tokenResp, err := pc.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	err = pc.RatingVideo(ctx, reelID, false, tokenResp.AccessToken)
	if err != nil {
		return err
	}

	return nil
}

func (reel *reelHandlerServiceImpl) CreateReel(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error) {
	var (
		reelResponse *model.ReelResponse
		reelBaseInfo model.ReelBaseInfo
	)

	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	userID := owner.Sub.String()
	if len(args.Media) > 0 {
		if len(args.Media) > 0 {
			for _, file := range args.Media {
				if !utils.ValidateBase64Size(file.StrBase64, applicationInfo.MaxFileSize) {
					return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
				}
			}
		}
	}

	reelBaseInfo = model.ReelBaseInfo{
		OwnerID:            userID,
		ApprovingStatus:    model.ReelApprovingStatusPending,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Title:              args.Title,
		Type:               model.PostReelType,
		Description:        args.Description,
		Content:            args.Content,
		Sound:              args.Sound,
		Tags:               args.Tags,
		Status:             args.Status,
		Participants:       args.Participants,
		IsAllowComment:     args.IsAllowComment,
		ScheduledAt:        args.ScheduledAt,
		NotificationStatus: model.NotificationSendStatusSent,
	}

	if len(args.Media) > 0 {
		if uploadResp, err := reel.UploadToPeerTube(context.Background(), reelBaseInfo, args.Media[0].ByteFile, owner); err == nil {
			reelBaseInfo.Media = []model.Media{
				{
					URL:  uploadResp.Details.PlaylistURL,
					Type: "video",
				},
			}
			reelBaseInfo.Thumbnail = model.Media{
				URL:  fmt.Sprintf("%s/%s", global.Config.PeerTube.BaseURL, uploadResp.Details.ThumbnailPath),
				Type: "image",
			}
			reelBaseInfo.ID = uploadResp.Video.UUID
		} else {
			return nil, err
		}
	}

	reelResponse = &model.ReelResponse{
		ReelBaseInfo: reelBaseInfo,
	}

	return reelResponse, nil
}

func (reel *reelHandlerServiceImpl) UploadToPeerTube(ctx context.Context, reelInfo model.ReelBaseInfo, videoFile []byte, owner model.JwtPayloadKc) (*model.VideoUploadResponse, error) {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube user: %w", err)
	}
	fileName := fmt.Sprintf("%s.mp4", bson.NewObjectID())

	uploadReq := model.PeerTubeVideoUploadRequest{
		ChannelID:       userMapping.PeerTubeChannelIDs[0],
		Name:            reelInfo.Title,
		Description:     reelInfo.Content,
		Privacy:         model.PeerTubePrivacyPrivate,
		Tags:            reelInfo.Tags,
		WaitTranscoding: false,
		FileName:        fileName,
		FileSize:        int64(len(videoFile)),
		Support:         reelInfo.Description,
	}

	if reelInfo.IsAllowComment {
		uploadReq.CommentsPolicy = 1
	} else {
		uploadReq.CommentsPolicy = 0
	}

	videoResp, err := reel.peerTubeService.UploadVideoPeerTube(ctx, videoFile, userMapping, uploadReq)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to PeerTube: %w", err)
	}

	return videoResp, nil
}

func (reel *reelHandlerServiceImpl) UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error {
	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	updateReq := reel.BuildPeerTubeUpdateRequest(args)

	if err := reel.peerTubeService.UpdateVideoInPeerTube(ctx, reelID, updateReq, userMapping); err != nil {
		return fmt.Errorf("failed to update video in PeerTube: %w", err)
	}

	return nil
}

func (reel *reelHandlerServiceImpl) UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error {
	var (
		wg          sync.WaitGroup
		userMapping *model.PeerTubeUserMapping
		appInfo     *types.ApplicationDto
		err         error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		userMapping, err = reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		_, appInfo, err = application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	if !utils.ValidateBase64Size(args.Media[0], appInfo.MaxFileSize) {
		return fmt.Errorf("media size exceeds limit")
	}

	updateReq := reel.BuildPeerTubeUpdateRequest(args)

	if err := reel.peerTubeService.UpdateVideoInPeerTube(ctx, reelID, updateReq, userMapping); err != nil {
		return fmt.Errorf("failed to update video in PeerTube: %w", err)
	}

	return nil
}

func (reel *reelHandlerServiceImpl) UpdateReel(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error) {
	var (
		media        []model.Media
		thumbnail    model.Media
		reelResponse *model.ReelResponse
		reelBaseInfo model.ReelBaseInfo
		err          error
	)

	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	parsedID, err := bson.ObjectIDFromHex(reelID)
	if err != nil {
		return nil, err
	}

	reelBaseInfo, err = reel.reelRepo.FindOneByID(ctx, parsedID, &b)

	if err != nil {
		return nil, err
	}

	if reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusPending {
		return nil, errors.New("you are not allowed to update this reel")
	}

	if len(args.Media) > 0 || args.Thumbnail != nil {
		var fileUrls []string
		var images []model.ImageDto

		web3StorageClient := httpclient.NewWeb3StorageClient()

		if len(args.Media) > 0 {
			for _, file := range args.Media {
				if !utils.ValidateBase64Size(file, applicationInfo.MaxFileSize) {
					return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
				}
				images = append(images, model.ImageDto{
					Key:    "media" + time.Now().String(),
					Base64: file,
				})
			}
		}
		if args.Thumbnail != nil {
			if !utils.ValidateBase64Size(*args.Thumbnail, applicationInfo.MaxFileSize) {
				return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
			}
			images = append(images, model.ImageDto{
				Key:    "thumbnail" + time.Now().String(),
				Base64: *args.Thumbnail,
			})
		}

		if len(images) > 0 {
			_, uploadResponse, err := web3StorageClient.UploadFile(&model.UploadFileDto{
				Images: images,
				Tag:    "media",
			})

			if err != nil {
				return &model.ReelResponse{}, err
			}

			for _, file := range uploadResponse {
				if strings.Contains(file.Key, "thumbnail") {
					thumbnail = model.Media{
						URL:  file.Url,
						Type: "image",
					}
				} else {
					fileUrls = append(fileUrls, file.Url)
				}
			}

			if len(fileUrls) > 0 {
				for _, fileUrl := range fileUrls {
					media = append(media, model.Media{
						URL:  fileUrl,
						Type: "image",
					})
				}
			}
		}
	}

	if len(media) > 0 {
		reelBaseInfo.Media = media
	}

	if args.Thumbnail != nil {
		reelBaseInfo.Thumbnail = thumbnail
	}

	if args.Title != nil {
		reelBaseInfo.Title = *args.Title
	}

	if args.Description != nil {
		reelBaseInfo.Description = *args.Description
	}

	if args.Content != nil {
		reelBaseInfo.Content = *args.Content
	}

	if args.Tags != nil {
		reelBaseInfo.Tags = args.Tags
	}

	if args.IsAllowComment != nil {
		reelBaseInfo.IsAllowComment = *args.IsAllowComment
	}
	reelBaseInfo.UpdatedAt = time.Now()

	err = reel.reelRepo.UpdateReelByID(ctx, parsedID, reelBaseInfo)

	if err != nil {
		return reelResponse, err
	}

	reelResponse = &model.ReelResponse{
		ReelBaseInfo: reelBaseInfo,
	}

	return reelResponse, nil
}

func (reel *reelHandlerServiceImpl) ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string) (*model.ReelResponse, error) {
	var (
		wg        sync.WaitGroup
		tokenResp *model.PeerTubeTokenResponse
		err       error
		pc        = httpclient.NewPeerTubeClient()
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		tokenResp, err = pc.GetAdminToken(ctx)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user token: %w", err)
	}

	if args.ApprovingStatus == model.ReelApprovingStatusApproved {
		if err := reel.peerTubeService.UpdateVideoStatusInPeerTube(
			context.Background(),
			args.ReelID,
			model.PeerTubePrivacyPublic,
			tokenResp.AccessToken,
		); err != nil {
			fmt.Printf("Failed to update PeerTube status for reel %s: %v\n", args.ReelID, err)
		}
	} else {
		if err := reel.peerTubeService.UpdateVideoStatusInPeerTube(
			context.Background(),
			args.ReelID,
			model.PeerTubePrivacyUnlisted,
			tokenResp.AccessToken,
		); err != nil {
			fmt.Printf("Failed to update PeerTube status for reel %s: %v\n", args.ReelID, err)
		}
	}

	approvedReelStatusArgs := model.ApprovedReelsBaseInfo{
		ReelID:          args.ReelID,
		ApprovingStatus: args.ApprovingStatus,
		ApprovedBy:      userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err = reel.reelRepo.NewApprovedReelRecord(ctx, approvedReelStatusArgs)

	if err != nil {
		return nil, err
	}

	reelBaseInfo, err := reels.ReelInfoService().GetReelByIDForAdmin(ctx, args.ReelID, apiKey)
	if err != nil {
		return nil, err
	}

	return reelBaseInfo, nil
}

func (reel *reelHandlerServiceImpl) DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error {
	if err := reel.peerTubeService.DeleteVideoFromPeerTube(context.Background(), reelID); err != nil {
		fmt.Printf("Failed to delete PeerTube video for reel %s: %v\n", reelID, err)
	}

	return nil
}

func (reel *reelHandlerServiceImpl) DeleteReel(ctx context.Context, reelID string, userID string, key string) error {
	if err := reel.peerTubeService.DeleteVideoFromPeerTube(context.Background(), reelID); err != nil {
		fmt.Printf("Failed to delete PeerTube video for reel %s: %v\n", reelID, err)
	}

	return nil
}

func (reel *reelHandlerServiceImpl) BuildPeerTubeUpdateRequest(args model.UpdateReelArgs) model.PeerTubeVideoUpdateRequest {
	updateReq := model.PeerTubeVideoUpdateRequest{}

	if args.Title != nil {
		updateReq.Name = *args.Title
	}

	if args.Description != nil {
		updateReq.Description = *args.Content
	}

	if args.Content != nil {
		updateReq.Support = *args.Description
	}

	if args.Tags != nil {
		updateReq.Tags = args.Tags
	}

	if args.IsAllowComment != nil {
		commentsPolicy := 0 // disabled
		if *args.IsAllowComment {
			commentsPolicy = 1 // enabled
		}
		updateReq.CommentsPolicy = &commentsPolicy
	}

	return updateReq
}

func (reel *reelHandlerServiceImpl) CreateReelCommentInPeerTube(ctx context.Context, videoUUID string, req *model.CreateReelCommentRequest, userID string, inReplyToID *int, apiKey string) (*model.PeerTubeComment, error) {
	userMapping, err := peertube.PeerTubeService().GetPeerTubeUserMapping(ctx, userID)
	if err != nil {
		if err.Error() == "PeerTube user mapping not found for user "+userID {
			userInfo, exists := ctx.Value("payload").(model.JwtPayloadKc)
			if !exists {
				return nil, fmt.Errorf("user info not found in context")
			}

			userMapping, err = peertube.PeerTubeService().GetOrCreatePeerTubeUser(ctx, userInfo)
			if err != nil {
				return nil, fmt.Errorf("failed to create PeerTube user: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to get PeerTube user mapping: %w", err)
		}
	}

	ptClient := httpclient.NewPeerTubeClient()
	tokenResp, err := ptClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)
	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	createReq := model.CreatePeerTubeCommentRequest{
		Text:        req.Content,
		InReplyToID: inReplyToID,
	}

	ptComment, err := ptClient.CreateComment(ctx, videoUUID, createReq, tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment in PeerTube: %w", err)
	}

	reelBaseInfo, err := reels.ReelInfoService().GetReelByID(ctx, videoUUID, userID, apiKey, bson.M{})

	if err != nil {
		return nil, fmt.Errorf("failed to get reel by ID: %w", err)
	}

	if err := reels.ReelNotificationService().SendCommentNotifications(ctx, ptComment, reelBaseInfo, apiKey, userID); err != nil {
		global.Logger.Error("Failed to send comment notifications", zap.Error(err))
	}

	return ptComment, nil
}
