package impl

import (
	"context"
	"ecom/internal/service/recommendation"
	"time"

	"ecom/internal/model"
	"ecom/internal/repo"
)

type KeywordLoggingService struct {
	searchHistoryRepo repo.ISearchHistoryRepository
	keywordStatsRepo  repo.IKeywordStatsRepository
	userProfileRepo   repo.IUserProfileRepository
}

func NewKeywordLoggingService(
	searchHistoryRepo repo.ISearchHistoryRepository,
	keywordStatsRepo repo.IKeywordStatsRepository,
	userProfileRepo repo.IUserProfileRepository,
) recommendation.IKeywordLoggingService {
	return &KeywordLoggingService{
		searchHistoryRepo: searchHistoryRepo,
		keywordStatsRepo:  keywordStatsRepo,
		userProfileRepo:   userProfileRepo,
	}
}

func (s *KeywordLoggingService) LogKeyword(ctx context.Context, keyword, userID, apiKey string, metadata map[string]interface{}) error {
	history := &model.SearchHistory{
		UserID:     userID,
		Query:      keyword,
		SearchType: model.ReelSearchHistoryType,
		Metadata:   metadata,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		APIKey:     apiKey,
	}

	err := s.searchHistoryRepo.Create(ctx, history)
	if err != nil {
		return err
	}

	err = s.UpdateStats(ctx, keyword, apiKey)
	if err != nil {
		return err
	}

	err = s.userProfileRepo.AddSearchKeyword(ctx, userID, apiKey, keyword)
	if err != nil {
		return err
	}

	err = s.userProfileRepo.IncrementSearchCount(ctx, userID, apiKey)
	if err != nil {
		return err
	}

	return nil
}

func (s *KeywordLoggingService) UpdateStats(ctx context.Context, keyword, apiKey string) error {
	return s.keywordStatsRepo.UpdateOrCreate(ctx, keyword, apiKey, 1)
}
