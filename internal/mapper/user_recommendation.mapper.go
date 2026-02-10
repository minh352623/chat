package mapper

import (
	"ecom/internal/model"
)

type IUserRecommendationMapper interface {
	MapCreateArgsToEntity(args model.CreateViewStatsArgs) model.ViewStats
	MapUpdateArgsToUpdateDoc(args model.UpdateViewStatsArgs) map[string]interface{}
	MapEntityToResponse(entity model.ViewStats) model.ViewStats
}

type userRecommendationMapper struct{}

func NewUserRecommendationMapper() IUserRecommendationMapper {
	return &userRecommendationMapper{}
}

func (m *userRecommendationMapper) MapCreateArgsToEntity(args model.CreateViewStatsArgs) model.ViewStats {
	return model.ViewStats{
		UserID:              args.UserID,
		Age:                 args.Age,
		Gender:              args.Gender,
		Language:            args.Language,
		AvgDailyWatchTimeMs: args.AvgDailyWatchTimeMs,
		DeviceType:          args.DeviceType,
		PreferredCreators:   args.PreferredCreators,
		Region:              args.Region,
	}
}

func (m *userRecommendationMapper) MapUpdateArgsToUpdateDoc(args model.UpdateViewStatsArgs) map[string]interface{} {
	updateDoc := make(map[string]interface{})

	if args.Age != nil {
		updateDoc["age"] = *args.Age
	}
	if args.Gender != nil {
		updateDoc["gender"] = *args.Gender
	}
	if args.Language != nil {
		updateDoc["language"] = *args.Language
	}
	if args.AvgDailyWatchTimeMs != nil {
		updateDoc["avg_daily_watch_time_ms"] = *args.AvgDailyWatchTimeMs
	}
	if args.DeviceType != nil {
		updateDoc["device_type"] = *args.DeviceType
	}
	if args.PreferredCreators != nil {
		updateDoc["preferred_creators"] = *args.PreferredCreators
	}
	if args.Region != nil {
		updateDoc["region"] = *args.Region
	}

	return updateDoc
}

func (m *userRecommendationMapper) MapEntityToResponse(entity model.ViewStats) model.ViewStats {
	return entity
}
