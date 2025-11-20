package impl

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/reels"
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
		reelResponse *model.ReelResponse
		reelBaseInfo model.ReelBaseInfo
		err          error
	)

	if len(args.Media) > 0 {
		var fileUrls []string
		var images []model.ImageDto

		web3StorageClient := httpclient.NewWeb3StorageClient()
		for _, file := range args.Media {
			images = append(images, model.ImageDto{
				Key:    "media" + time.Now().String(),
				Base64: file,
			})
		}

		_, uploadResponse, err := web3StorageClient.UploadFile(&model.UploadFileDto{
			Images: images,
			Tag:    "media",
		})

		if err != nil {
			return &model.ReelResponse{}, err
		}

		for _, file := range uploadResponse {
			fileUrls = append(fileUrls, file.Url)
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

	reelBaseInfo = model.ReelBaseInfo{
		ID:                 bson.NewObjectID(),
		OwnerID:            userID,
		Media:              media,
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
