package viewer_stats

import (
	"context"
	"ecom/internal/model"
)

type (
	IViewerStatsService interface {
		CreateViewerStats(ctx context.Context, args model.CreateViewStatsArgs) (*model.ViewStats, error)
		GetViewerStatsByID(ctx context.Context, id string) (*model.ViewStats, error)
		GetViewerStatsByUserID(ctx context.Context, userID string, pagination model.ViewStatsPaginationParams) (*model.ViewerStatsPaginationResponse, error)
		UpdateViewerStats(ctx context.Context, id string, args model.UpdateViewStatsArgs) (*model.ViewStats, error)
		DeleteViewerStats(ctx context.Context, id string) error
		GetViewerStatsByFilters(ctx context.Context, filters model.ViewerStatsFilters, pagination model.ViewStatsPaginationParams) (*model.ViewerStatsPaginationResponse, error)
		GetViewerStatistic(ctx context.Context, userID string) (*model.ViewerStatistic, error)
	}
)

var (
	localViewerStatsService IViewerStatsService
)

func InitViewerStatsService(service IViewerStatsService) {
	localViewerStatsService = service
}

func UserRecommendationService() IViewerStatsService {
	if localViewerStatsService == nil {
		panic("IViewerStatsService not initialized")
	}
	return localViewerStatsService
}
