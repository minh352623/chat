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
			reelBaseInfo, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, scheduledReel.ReelID, &scheduledReel.CreatedBy, "", nil)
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
