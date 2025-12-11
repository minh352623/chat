package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	searchHistory "ecom/internal/service/search"
	"ecom/pkg/pagination"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type service struct {
	repo repo.ISearchHistoryRepository
}

func NewSearchHistoryService(repo repo.ISearchHistoryRepository) searchHistory.ISearchHistoryService {
	return &service{repo: repo}
}

func (s *service) RecordSearch(ctx context.Context, userID, query string, searchType model.SearchHistoryType, metadata map[string]interface{}) error {
	history := &model.SearchHistory{
		UserID:     userID,
		Query:      query,
		SearchType: searchType,
		Metadata:   metadata,
	}

	return s.repo.Create(ctx, history)
}

func (s *service) CursorSearchHistory(ctx context.Context, userID string, searchType *model.SearchHistoryType, cursor *string, limit int) ([]model.SearchHistory, string, error) {
	cursorInfo, err := pagination.DecodeCursor(*cursor)
	filter := bson.M{}
	if err != nil {
		return []model.SearchHistory{}, "", fmt.Errorf("invalid cursor: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	filter = pagination.BuildCursorFilter(cursorInfo, filter)

	result, _, err := s.repo.List(ctx, model.SearchHistoryFilter{
		UserID:     userID,
		SearchType: searchType,
		Limit:      int64(limit + 1),
	}, &filter)

	if err != nil {
		return []model.SearchHistory{}, "", err
	}

	hasNext := len(result) > limit
	if hasNext {
		result = result[:limit]
	}
	var nextCursor string

	if hasNext && len(result) > 0 {
		lastSearch := result[len(result)-1]
		nextCursorInfo := pagination.CursorInfo{
			ID:        lastSearch.ID,
			CreatedAt: lastSearch.CreatedAt,
		}
		nextCursor, err = pagination.EncodeCursor(nextCursorInfo)
		if err != nil {
			return []model.SearchHistory{}, "", fmt.Errorf("failed to encode cursor: %w", err)
		}
	}

	return result, nextCursor, nil
}

func (s *service) GetSearchHistory(ctx context.Context, userID string, searchType *model.SearchHistoryType, fromDate, toDate *time.Time, page, pageSize int64) ([]model.SearchHistory, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	return s.repo.List(ctx, model.SearchHistoryFilter{
		UserID:     userID,
		SearchType: searchType,
		FromDate:   fromDate,
		ToDate:     toDate,
		Limit:      pageSize,
		Offset:     offset,
	}, nil)
}

func (s *service) DeleteSearchHistory(ctx context.Context, id, userID string) error {
	return s.repo.DeleteByID(ctx, id, userID)
}

func (s *service) ClearSearchHistory(ctx context.Context, userID string) error {
	return s.repo.DeleteAllForUser(ctx, userID)
}

func (s *service) GetSearchHistoryByID(ctx context.Context, id string) (model.SearchHistory, error) {
	return s.repo.GetSearchHistoryByID(ctx, id)
}
