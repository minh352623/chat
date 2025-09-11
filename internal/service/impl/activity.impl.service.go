package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
)

type ActivityServiceImpl struct {
	repo repo.IActivityRepository
}

func NewActivityServiceImpl(r repo.IActivityRepository) *ActivityServiceImpl {
	return &ActivityServiceImpl{repo: r}
}

func (s *ActivityServiceImpl) ListActivities(ctx context.Context, cursor string, limit int, userID string) (*model.ActivitiesResponse, error) {
	return s.repo.ListActivities(ctx, cursor, limit, userID)
}
