package mapper

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/reels"
	"time"
)

type IReelsMapper interface {
	ScheduleToReelBaseInfo(ctx context.Context, scheduledReel model.ReelSchedule) *model.ReelBaseInfo
	SchedulesToReelsBaseInfo(ctx context.Context, scheduledReels []model.ReelSchedule) []model.ReelBaseInfo
	MapReelBaseInfoToMappedInfo(reel model.ReelResponse, isTrending bool) model.ReelMappedInfo
}

type reelsMapper struct{}

func NewReelsMapper() IReelsMapper {
	return &reelsMapper{}
}

func (reel *reelsMapper) ScheduleToReelBaseInfo(ctx context.Context, scheduledReel model.ReelSchedule) *model.ReelBaseInfo {
	scheduleMetadata := scheduledReel.Metadata
	approvingStatus := model.ReelApprovingStatusApproved
	if scheduledReel.ScheduledAt.After(time.Now()) {
		approvingStatus = model.ReelApprovingStatusScheduled
	}
	if scheduleMetadata != nil {
		media := model.Media{
			URL:  scheduleMetadata.Media,
			Type: "video",
		}
		thumbnail := model.Media{
			URL:  scheduleMetadata.Thumbnail,
			Type: "image",
		}
		isInternalUser := true
		return &model.ReelBaseInfo{
			ID:                 scheduledReel.ID.Hex(),
			Title:              scheduleMetadata.Title,
			Type:               model.PostReelType,
			Description:        scheduleMetadata.Description,
			OwnerID:            scheduledReel.CreatedBy,
			Content:            scheduleMetadata.Title,
			Media:              []model.Media{media},
			Thumbnail:          thumbnail,
			Tags:               scheduleMetadata.Tags,
			Status:             scheduleMetadata.Status,
			ApprovingStatus:    approvingStatus,
			IsAllowComment:     scheduleMetadata.IsAllowComment,
			CreatedAt:          scheduledReel.CreatedAt,
			UpdatedAt:          scheduledReel.UpdatedAt,
			ScheduledAt:        &scheduledReel.ScheduledAt,
			NotificationStatus: model.NotificationSendStatusUnsent,
			IsInternalOwner:    &isInternalUser,
		}
	} else {
		if scheduledReel.ReelID != "" {
			approveStatus := string(model.ReelApprovingStatusScheduled)
			reelBaseInfo, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, scheduledReel.ReelID, &scheduledReel.CreatedBy, "", &approveStatus)
			if err == nil {
				reelBaseInfo.ReelBaseInfo.ApprovingStatus = approvingStatus
				return &reelBaseInfo.ReelBaseInfo
			}
		}
		return nil
	}
}

func (reel *reelsMapper) SchedulesToReelsBaseInfo(ctx context.Context, scheduledReels []model.ReelSchedule) []model.ReelBaseInfo {
	var reelsBaseInfo []model.ReelBaseInfo
	for _, scheduledReel := range scheduledReels {
		parseToReelBaseInfo := reel.ScheduleToReelBaseInfo(ctx, scheduledReel)
		if parseToReelBaseInfo != nil {
			reelsBaseInfo = append(reelsBaseInfo, *parseToReelBaseInfo)
		} else {
			continue
		}
	}
	return reelsBaseInfo
}

func (reel *reelsMapper) MapReelBaseInfoToMappedInfo(reelBaseInfo model.ReelResponse, isTrending bool) model.ReelMappedInfo {
	var durationMs *int
	if len(reelBaseInfo.Media) > 0 && reelBaseInfo.Media[0].Duration != nil {
		duration := *reelBaseInfo.Media[0].Duration * 1000
		durationMs = &duration
	}

	var thumbnailURL string
	if reelBaseInfo.Thumbnail.URL != "" {
		thumbnailURL = reelBaseInfo.Thumbnail.URL
	}

	if reelBaseInfo.Language == "" {
		reelBaseInfo.Language = "vietnamese"
	}

	return model.ReelMappedInfo{
		CreatorID:    reelBaseInfo.OwnerID,
		UploadTime:   reelBaseInfo.CreatedAt.Unix(),
		DurationMs:   durationMs,
		Category:     reelBaseInfo.Categories,
		Tags:         reelBaseInfo.Tags,
		Language:     reelBaseInfo.Language,
		SoundID:      reelBaseInfo.Sound.URL,
		ThumbnailURL: thumbnailURL,
		IsTrending:   isTrending,
	}
}
