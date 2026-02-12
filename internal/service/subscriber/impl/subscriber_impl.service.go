package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/subscriber"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"
)

type subscriberServiceImpl struct {
	viewerStatsRepo repo.ISubscriberRepository
}

func NewSubscriberServiceImpl(
	subscriberRepo repo.ISubscriberRepository,
) subscriber.ISubscriberService {
	return &subscriberServiceImpl{
		viewerStatsRepo: subscriberRepo,
	}
}

func (urs *subscriberServiceImpl) CreateSubscriber(ctx context.Context, args model.CreateSubscriberArgs) (*model.Subscriber, error) {
	existing, err := urs.viewerStatsRepo.FindByUserID(ctx, args.UserID)
	if err == nil && existing.UserID != "" {
		return nil, errors.New("user recommendation already exists for this user")
	}

	userRecommendation := model.Subscriber{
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

func (urs *subscriberServiceImpl) GetSubscriberByID(ctx context.Context, id string) (*model.Subscriber, error) {
	result, err := urs.viewerStatsRepo.FindByID(ctx, id)
	if err != nil {
		slog.Error("failed to get user recommendation by ID",
			"error", err,
			"id", id)
		return nil, err
	}

	return &result, nil
}

func (urs *subscriberServiceImpl) GetSubscriberByUserID(ctx context.Context, userID string, pagination model.SubscriberPaginationParams) (*model.Subscriber, error) {
	var (
		avgWatchTime *dtos.AverageWatchTimeResponse
		result       model.Subscriber
		err          error
	)
	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		avgWatchTime, err = user.UserService().GetAverageWatchTime(ctx, userID)
		return err
	})
	g.Go(func() error {
		result, err = urs.viewerStatsRepo.FindByUserID(ctx, userID)
		return err
	})
	if err = g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to get user recommendation by ID: %w", err)
	}

	result.AvgDailyWatchTimeMs = avgWatchTime.Data.AverageWatchTimeMs

	return &result, nil
}

func (urs *subscriberServiceImpl) UpdateSubscriber(ctx context.Context, id string, args model.UpdateSubscriberArgs) (*model.Subscriber, error) {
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

func (urs *subscriberServiceImpl) DeleteSubscriber(ctx context.Context, id string) error {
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

func (urs *subscriberServiceImpl) GetSubscriberByFilters(ctx context.Context, filters model.SubscriberFilters, pagination model.SubscriberPaginationParams) (*model.SubscriberPaginationResponse, error) {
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

	response := model.SubscriberPaginationResponse{
		PaginationResponse: model.PaginationResponse{
			PaginationRequest: model.PaginationRequest{
				Page:  &page,
				Limit: &limit,
			},
			TotalPages:   totalPages,
			TotalRecords: total,
		},
		Data: []model.Subscriber{},
	}

	if len(data) > 0 {
		response.Data = data
		var itemIds []string

		for _, item := range data {
			itemIds = append(itemIds, item.UserID)
		}

		subscriberAvgWatchTime, err := user.UserService().GetAverageWatchTimeForUsers(ctx, itemIds)
		if err != nil {
			return nil, fmt.Errorf("failed to get average watch time %s", err)
		}

		mappedAvgWatchTime := make(map[string]int64)
		if subscriberAvgWatchTime != nil && len((*subscriberAvgWatchTime).Data) > 0 {
			listAvgWatchTime := (*subscriberAvgWatchTime).Data
			for _, item := range listAvgWatchTime {
				mappedAvgWatchTime[item.UserID] = item.AverageWatchTimeMs
			}
		}

		fmt.Println(itemIds, mappedAvgWatchTime)
		for idx, item := range response.Data {
			if _, ok := mappedAvgWatchTime[item.UserID]; ok {
				response.Data[idx].AvgDailyWatchTimeMs = mappedAvgWatchTime[item.UserID]
			}
		}
	}

	return &response, nil
}

func (urs *subscriberServiceImpl) GetSubscriberStatistic(ctx context.Context, userID string) (*model.SubscriberStatistic, error) {
	filters := model.SubscriberFilters{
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
