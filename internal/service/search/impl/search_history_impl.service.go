package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/recommendation"
	searchHistory "ecom/internal/service/search"
	"ecom/pkg/pagination"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type service struct {
	repo repo.ISearchHistoryRepository
}

func NewSearchHistoryService(repo repo.ISearchHistoryRepository) searchHistory.ISearchHistoryService {
	return &service{repo: repo}
}

func (s *service) SearchWithRecommendations(ctx context.Context, userID, query string, searchType model.SearchHistoryType, metadata map[string]interface{}, apiKey string) error {
	// 1. Log the search
	var (
		wg  sync.WaitGroup
		err error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		err = recommendation.GetKeywordLoggingService().LogKeyword(ctx, query, userID, apiKey, map[string]interface{}{
			"ip": "",
		})
	}()
	go func() {
		defer wg.Done()
		recommendation.GetKeywordLoggingService().SyncRecommendations()
	}()
	wg.Wait()

	if err != nil {
		return err
	}

	// 2. Get recommendations
	req := model.RecommendationArgs{
		Keyword:      query,
		UserID:       userID,
		APIKey:       apiKey,
		Limit:        10,
		IncludeCBF:   true,
		IncludeCF:    true,
		IncludeTrend: true,
	}

	resp, err := recommendation.GetRecommendationRankingService().GetRecommendations(ctx, req)
	if err != nil {
		return err
	}

	// 3. Use recommendations
	fmt.Printf("Query: %s\n", resp.Keyword)
	fmt.Println("All Recommendations:")
	for _, rec := range resp.AllRecommendations {
		fmt.Printf("  - %s (score: %.2f, reason: %s)\n", rec.Keyword, rec.Score, rec.Reason)
	}

	return nil
}

func (s *service) RecordSearch(ctx context.Context, userID, query string, searchType model.SearchHistoryType, metadata map[string]interface{}, apiKey string) error {
	history := &model.SearchHistory{
		UserID:     userID,
		Query:      query,
		SearchType: searchType,
		Metadata:   metadata,
		APIKey:     apiKey,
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
