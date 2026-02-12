package impl

import (
	"context"
	"ecom/internal/repo"
	"ecom/internal/service/activities"
	"ecom/internal/vo"
)

type activityService struct {
	activityRepo repo.IActivityRepository
}

func (a activityService) ListActivities(ctx context.Context, cursor string, limit int, userID string, apiKey string, email string) (*vo.ActivitiesResponse, error) {
	return a.activityRepo.ListActivities(ctx, cursor, limit, userID, apiKey, email)
}

func (a activityService) GetActivityById(ctx context.Context, id string, userID string, apiKey string, email string) (*vo.ActivityItem, error) {
	return a.activityRepo.GetActivityById(ctx, id, userID, apiKey, email)
}

func NewActivityService(
	activityRepo repo.IActivityRepository,
) activities.IActivityService {
	return &activityService{
		activityRepo: activityRepo,
	}
}
