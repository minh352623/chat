package activities

import (
	"context"
	"ecom/internal/vo"
)

type IActivityService interface {
	ListActivities(ctx context.Context, cursor string, limit int, userID string, apiKey string, email string) (*vo.ActivitiesResponse, error)
	GetActivityById(ctx context.Context, id string, userID string, apiKey string, email string) (*vo.ActivityItem, error)
}

var localActivityService IActivityService

func InitActivityService(svc IActivityService) {
	localActivityService = svc
}

func ActivityService() IActivityService {
	if localActivityService == nil {
		panic("ActivityService not initialized")
	}
	return localActivityService
}
