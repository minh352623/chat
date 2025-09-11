package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/activities"
)

type activityService struct {
	activityRepo repo.IActivityRepository
}

func (a activityService) ListActivities(ctx context.Context, cursor string, limit int, userID string) (*model.ActivitiesResponse, error) {
	return a.activityRepo.ListActivities(ctx, cursor, limit, userID)
}

func NewActivityService(
	activityRepo repo.IActivityRepository,
) activities.IActivityService {
	return &activityService{
		activityRepo: activityRepo,
	}
}
