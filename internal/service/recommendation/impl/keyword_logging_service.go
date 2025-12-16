package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/recommendation"
	"time"

	"ecom/internal/model"
	"ecom/internal/repo"

	"go.uber.org/zap"
)

type KeywordLoggingService struct {
	searchHistoryRepo repo.ISearchHistoryRepository
	keywordStatsRepo  repo.IKeywordStatsRepository
	userProfileRepo   repo.IUserProfileRepository
	cbfService        recommendation.ICBFService
	cfService         recommendation.ICFService
}

func NewKeywordLoggingService(
	searchHistoryRepo repo.ISearchHistoryRepository,
	keywordStatsRepo repo.IKeywordStatsRepository,
	userProfileRepo repo.IUserProfileRepository,
	cbfService recommendation.ICBFService,
	cfService recommendation.ICFService,
) recommendation.IKeywordLoggingService {
	return &KeywordLoggingService{
		searchHistoryRepo: searchHistoryRepo,
		keywordStatsRepo:  keywordStatsRepo,
		userProfileRepo:   userProfileRepo,
		cbfService:        cbfService,
		cfService:         cfService,
	}
}

func (s *KeywordLoggingService) SyncRecommendations() {
	_, applications, err := application.ApplicationInfo().GetApplicationInfo(context.Background(), &types.GetAcademicYearWithPaginationParams{
		PaginationRequest: model.PaginationRequest{
			Page:  nil,
			Limit: nil,
		},
		Q: "",
	}, true)

	if err != nil {
		global.Logger.Error("❌ Failed to fetch applications", zap.Error(err))
		return
	}

	for _, app := range applications {
		if app.ApiKey == "" {
			continue
		}

		err := s.cbfService.ComputeSimilarityMatrix(context.Background(), app.ApiKey)
		if err != nil {
			global.Logger.Error("❌ Failed to compute similarity matrix",
				zap.String("api_key", app.ApiKey),
				zap.String("app_name", app.Name),
				zap.Error(err),
			)
		}

		err = s.cfService.ComputeKeywordCoOccurrence(context.Background(), app.ApiKey)
		if err != nil {
			global.Logger.Error("❌ Failed to compute co-occurrence",
				zap.String("api_key", app.ApiKey),
				zap.String("app_name", app.Name),
				zap.Error(err),
			)
		}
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
