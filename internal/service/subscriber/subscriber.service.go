package subscriber

import (
	"context"
	"ecom/internal/model"
)

type (
	ISubscriberService interface {
		CreateSubscriber(ctx context.Context, args model.CreateSubscriberArgs) (*model.Subscriber, error)
		GetSubscriberByID(ctx context.Context, id string) (*model.Subscriber, error)
		GetSubscriberByUserID(ctx context.Context, userID string, pagination model.SubscriberPaginationParams) (*model.SubscriberPaginationResponse, error)
		UpdateSubscriber(ctx context.Context, id string, args model.UpdateSubscriberArgs) (*model.Subscriber, error)
		DeleteSubscriber(ctx context.Context, id string) error
		GetSubscriberByFilters(ctx context.Context, filters model.SubscriberFilters, pagination model.SubscriberPaginationParams) (*model.SubscriberPaginationResponse, error)
		GetSubscriberStatistic(ctx context.Context, userID string) (*model.SubscriberStatistic, error)
	}
)

var (
	localSubscriberService ISubscriberService
)

func InitSubscriberService(service ISubscriberService) {
	localSubscriberService = service
}

func SubscriberService() ISubscriberService {
	if localSubscriberService == nil {
		panic("ISubscriberService not initialized")
	}
	return localSubscriberService
}
