package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/viewer_stats"
	"errors"
	"log/slog"
	"time"
)

type viewerStatsServiceImpl struct {
	viewerStatsRepo repo.IViewerStatsRepository
}

func NewViewerStatsServiceImpl(
	viewerStatsRepo repo.IViewerStatsRepository,
) viewer_stats.IViewerStatsService {
	return &viewerStatsServiceImpl{
		viewerStatsRepo: viewerStatsRepo,
	}
}

func (urs *viewerStatsServiceImpl) CreateViewerStats(ctx context.Context, args model.CreateViewStatsArgs) (*model.ViewStats, error) {
	existing, err := urs.viewerStatsRepo.FindByUserID(ctx, args.UserID)
	if err == nil && existing.UserID != "" {
		return nil, errors.New("user recommendation already exists for this user")
	}

	userRecommendation := model.ViewStats{
		UserID:              args.UserID,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
		Age:                 args.Age,
		Gender:              args.Gender,
		Language:            args.Language,
		AvgDailyWatchTimeMs: args.AvgDailyWatchTimeMs,
		DeviceType:          args.DeviceType,
		PreferredCreators:   args.PreferredCreators,
		Region:              args.Region,
	}

	result, err := urs.viewerStatsRepo.Create(ctx, userRecommendation)
	if err != nil {
		slog.Error("failed to create user recommendation",
			"error", err,
			"user_id", args.UserID)
		return nil, err
	}

	slog.Info("user recommendation created successfully",
		"user_id", args.UserID,
		"id", result.ID.Hex())

	return &result, nil
}

func (urs *viewerStatsServiceImpl) GetViewerStatsByID(ctx context.Context, id string) (*model.ViewStats, error) {
	result, err := urs.viewerStatsRepo.FindByID(ctx, id)
	if err != nil {
		slog.Error("failed to get user recommendation by ID",
			"error", err,
			"id", id)
		return nil, err
	}

	return &result, nil
}

func (urs *viewerStatsServiceImpl) GetViewerStatsByUserID(ctx context.Context, userID string, pagination model.ViewStatsPaginationParams) (*model.ViewerStatsPaginationResponse, error) {
	filters := model.ViewerStatsFilters{
		UserID: &userID,
	}

	data, total, err := urs.viewerStatsRepo.List(ctx, filters, pagination)
	if err != nil {
		slog.Error("failed to get user recommendations by user ID",
			"error", err,
			"user_id", userID)
		return nil, err
	}

	// Calculate pagination
	page := int64(1)
	limit := int64(10)
	if pagination.Page != nil {
		page = *pagination.Page
	}
	if pagination.Limit != nil {
		limit = *pagination.Limit
	}

	totalPages := (total + limit - 1) / limit

	response := model.ViewerStatsPaginationResponse{
		PaginationResponse: model.PaginationResponse{
			PaginationRequest: model.PaginationRequest{
				Page:  &page,
				Limit: &limit,
			},
			TotalPages:   totalPages,
			TotalRecords: total,
		},
		Data: data,
	}

	return &response, nil
}

func (urs *viewerStatsServiceImpl) UpdateViewerStats(ctx context.Context, id string, args model.UpdateViewStatsArgs) (*model.ViewStats, error) {
	// Check if recommendation exists
	existing, err := urs.viewerStatsRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("user recommendation not found")
	}

	// Update the recommendation
	result, err := urs.viewerStatsRepo.Update(ctx, id, args)
	if err != nil {
		slog.Error("failed to update user recommendation",
			"error", err,
			"id", id)
		return nil, err
	}

	slog.Info("user recommendation updated successfully",
		"id", id,
		"user_id", existing.UserID)

	return &result, nil
}

func (urs *viewerStatsServiceImpl) DeleteViewerStats(ctx context.Context, id string) error {
	existing, err := urs.viewerStatsRepo.FindByID(ctx, id)
	if err != nil {
		return errors.New("user recommendation not found")
	}

	err = urs.viewerStatsRepo.Delete(ctx, id)
	if err != nil {
		slog.Error("failed to delete user recommendation",
			"error", err,
			"id", id)
		return err
	}

	slog.Info("user recommendation deleted successfully",
		"id", id,
		"user_id", existing.UserID)

	return nil
}

func (urs *viewerStatsServiceImpl) GetViewerStatsByFilters(ctx context.Context, filters model.ViewerStatsFilters, pagination model.ViewStatsPaginationParams) (*model.ViewerStatsPaginationResponse, error) {
	data, total, err := urs.viewerStatsRepo.List(ctx, filters, pagination)
	if err != nil {
		slog.Error("failed to get recommendations by filters",
			"error", err,
			"filters", filters)
		return nil, err
	}

	// Calculate pagination
	page := int64(1)
	limit := int64(10)
	if pagination.Page != nil {
		page = *pagination.Page
	}
	if pagination.Limit != nil {
		limit = *pagination.Limit
	}

	totalPages := (total + limit - 1) / limit

	response := model.ViewerStatsPaginationResponse{
		PaginationResponse: model.PaginationResponse{
			PaginationRequest: model.PaginationRequest{
				Page:  &page,
				Limit: &limit,
			},
			TotalPages:   totalPages,
			TotalRecords: total,
		},
		Data: []model.ViewStats{},
	}

	if len(data) > 0 {
		response.Data = data
	}

	return &response, nil
}

func (urs *viewerStatsServiceImpl) GetViewerStatistic(ctx context.Context, userID string) (*model.ViewerStatistic, error) {
	filters := model.ViewerStatsFilters{
		UserID: &userID,
	}

	stats, err := urs.viewerStatsRepo.GetStats(ctx, filters)
	if err != nil {
		slog.Error("failed to get user recommendation stats",
			"error", err,
			"user_id", userID)
		return nil, err
	}

	return &stats, nil
}
