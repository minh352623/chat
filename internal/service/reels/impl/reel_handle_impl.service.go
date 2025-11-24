package impl

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/reels"
	"ecom/internal/utils"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type reelHandlerServiceImpl struct {
	reelRepo repo.IReelRepository
}

func NewReelHandlerServiceImpl(
	reelRepo repo.IReelRepository,
) reels.IReelHandlerService {
	return &reelHandlerServiceImpl{
		reelRepo: reelRepo,
	}
}

func (reel *reelHandlerServiceImpl) CreateReel(ctx context.Context, userID string, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error) {
	var (
		media        []model.Media
		thumbnail    model.Media
		reelResponse *model.ReelResponse
		reelBaseInfo model.ReelBaseInfo
		err          error
	)

	if len(args.Media) > 0 || args.Thumbnail != "" {
		var fileUrls []string
		var images []model.ImageDto

		web3StorageClient := httpclient.NewWeb3StorageClient()

		if len(args.Media) > 0 {
			for _, file := range args.Media {
				if !utils.ValidateBase64Size(file, 10240) {
					return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
				}
				images = append(images, model.ImageDto{
					Key:    "media" + time.Now().String(),
					Base64: file,
				})
			}
		}
		if args.Thumbnail != "" {
			if !utils.ValidateBase64Size(args.Thumbnail, 10240) {
				return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
			}
			images = append(images, model.ImageDto{
				Key:    "thumbnail" + time.Now().String(),
				Base64: args.Thumbnail,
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

	reelBaseInfo = model.ReelBaseInfo{
		ID:                 bson.NewObjectID(),
		OwnerID:            userID,
		Media:              media,
		Thumbnail:          thumbnail,
		ApprovingStatus:    model.ReelApprovingStatusPending,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Title:              args.Title,
		Type:               model.PostReelType,
		Info:               args.Info,
		Value:              args.Value,
		Description:        args.Description,
		Content:            args.Content,
		Sound:              args.Sound,
		Tags:               args.Tags,
		Status:             args.Status,
		Participants:       args.Participants,
		IsAllowComment:     args.IsAllowComment,
		ScheduledAt:        args.ScheduledAt,
		NotificationStatus: model.NotificationSendStatusUnsent,
	}

	if args.ScheduledAt == nil {
		reelBaseInfo.NotificationStatus = model.NotificationSendStatusSent
	} else {
		reelBaseInfo.NotificationStatus = model.NotificationSendStatusUnsent
		reelBaseInfo.ScheduledAt = args.ScheduledAt
		reelBaseInfo.Status = model.ReelStatusArchived
	}

	err = reel.reelRepo.NewReel(ctx, reelBaseInfo)

	if err != nil {
		return reelResponse, err
	}

	reelResponse = &model.ReelResponse{
		ReelBaseInfo: reelBaseInfo,
	}

	return reelResponse, nil
}

func (reel *reelHandlerServiceImpl) UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) (*model.ReelResponse, error) {
	reelResponse, err := reel.UpdateReel(ctx, userID, args, apiKey, reelID, bson.M{})

	if err != nil {
		return &model.ReelResponse{}, nil
	}

	return reelResponse, nil
}

func (reel *reelHandlerServiceImpl) UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) (*model.ReelResponse, error) {
	reelResponse, err := reel.UpdateReel(ctx, userID, args, apiKey, reelID, bson.M{
		"owner_id": userID,
	})

	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelHandlerServiceImpl) UpdateReel(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error) {
	var (
		media        []model.Media
		thumbnail    model.Media
		reelResponse *model.ReelResponse
		reelBaseInfo model.ReelBaseInfo
		err          error
	)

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
				if !utils.ValidateBase64Size(file, 10240) {
					return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
				}
				images = append(images, model.ImageDto{
					Key:    "media" + time.Now().String(),
					Base64: file,
				})
			}
		}
		if args.Thumbnail != nil {
			if !utils.ValidateBase64Size(*args.Thumbnail, 10240) {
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

	if args.Value != nil {
		reelBaseInfo.Value = *args.Value
	}

	if args.Info != nil {
		reelBaseInfo.Info = *args.Info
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

func (reel *reelHandlerServiceImpl) ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string) (*model.ReelBaseInfo, error) {
	parsedID, err := bson.ObjectIDFromHex(args.ReelID)
	if err != nil {
		return nil, err
	}
	reelBaseInfo, err := reel.reelRepo.FindOneByID(ctx, parsedID, &bson.M{})
	if err != nil {
		return nil, err
	}

	reelBaseInfo.ApprovingStatus = args.ApprovingStatus
	err = reel.reelRepo.UpdateOneByID(ctx, reelBaseInfo)
	if err != nil {
		return nil, err
	}

	approvedReelStatusArgs := model.ApprovedReelsBaseInfo{
		ReelID:          reelBaseInfo.ID,
		ApprovingStatus: args.ApprovingStatus,
		ApprovedBy:      userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err = reel.reelRepo.NewApprovedReelRecord(ctx, approvedReelStatusArgs)

	if err != nil {
		return nil, err
	}

	return &reelBaseInfo, nil
}

func (reel *reelHandlerServiceImpl) DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error {
	parsedID, err := bson.ObjectIDFromHex(reelID)
	if err != nil {
		return errors.New("reel not found")
	}

	reelResponse, err := reel.reelRepo.FindOneByID(ctx, parsedID, &bson.M{})

	if err != nil {
		return errors.New("reel not found")
	}

	return reel.reelRepo.DeleteReel(ctx, reelResponse, userID)
}

func (reel *reelHandlerServiceImpl) DeleteReel(ctx context.Context, reelID string, userID string, key string) error {
	parsedID, err := bson.ObjectIDFromHex(reelID)
	if err != nil {
		return errors.New("reel not found")
	}

	reelResponse, err := reel.reelRepo.FindOneByID(ctx, parsedID, &bson.M{
		"owner_id": userID,
	})

	if err != nil {
		return errors.New("reel not found")
	}

	return reel.reelRepo.DeleteReel(ctx, reelResponse, userID)
}
