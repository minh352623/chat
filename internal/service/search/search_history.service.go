package search_history

import (
	"context"
	"ecom/internal/model"
	"time"
)

type (
	ISearchHistoryService interface {
		RecordSearch(ctx context.Context, userID, query string, searchType model.SearchHistoryType, metadata map[string]interface{}, apiKey string) error
		GetSearchHistory(ctx context.Context, userID string, searchType *model.SearchHistoryType, fromDate, toDate *time.Time, page, pageSize int64) ([]model.SearchHistory, int64, error)
		CursorSearchHistory(ctx context.Context, userID string, searchType *model.SearchHistoryType, cursor *string, limit int) ([]model.SearchHistory, string, error)
		SearchWithRecommendations(ctx context.Context, userID, query string, searchType model.SearchHistoryType, metadata map[string]interface{}, apiKey string) error
		DeleteSearchHistory(ctx context.Context, id, userID string) error
		ClearSearchHistory(ctx context.Context, userID string) error
		GetSearchHistoryByID(ctx context.Context, id string) (model.SearchHistory, error)
	}
)

var (
	localSearchHistoryService ISearchHistoryService
)

func InitSearchHistory(searchService ISearchHistoryService) {
	localSearchHistoryService = searchService
}

func SearchHistoryService() ISearchHistoryService {
	if localSearchHistoryService == nil {
		panic("localSearchHistoryService not initialized")
	}
	return localSearchHistoryService
}
