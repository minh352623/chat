package mapper

import (
	"ecom/internal/model"
)

type ISubscriberMapper interface {
	MapCreateArgsToEntity(args model.CreateSubscriberArgs) model.Subscriber
	MapUpdateArgsToUpdateDoc(args model.UpdateSubscriberArgs) map[string]interface{}
	MapEntityToResponse(entity model.Subscriber) model.Subscriber
}

type subscriberMapper struct{}

func NewSubscriberMapper() ISubscriberMapper {
	return &subscriberMapper{}
}

func (m *subscriberMapper) MapCreateArgsToEntity(args model.CreateSubscriberArgs) model.Subscriber {
	return model.Subscriber{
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

func (m *subscriberMapper) MapUpdateArgsToUpdateDoc(args model.UpdateSubscriberArgs) map[string]interface{} {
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

func (m *subscriberMapper) MapEntityToResponse(entity model.Subscriber) model.Subscriber {
	return entity
}
