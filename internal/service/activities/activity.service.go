package activities

import (
	"context"
	"ecom/internal/model"
)

type IActivityService interface {
	ListActivities(ctx context.Context, cursor string, limit int, userID string) (*model.ActivitiesResponse, error)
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
