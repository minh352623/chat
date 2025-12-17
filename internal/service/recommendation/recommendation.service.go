package recommendation

import (
	"context"
	"ecom/internal/model"
	"ecom/pkg/pagination"
)

type (
	ICBFService interface {
		GenerateSimilarities(ctx context.Context, keyword string, apiKey string) ([]model.KeywordRelation, error)
		GetRelatedKeywords(ctx context.Context, keyword, apiKey string, limit int, cursor *string) ([]model.KeywordRecommendation, *string, error)
		ComputeSimilarityMatrix(ctx context.Context, apiKey string) error
		UpdateSimilarities(ctx context.Context, keyword, apiKey string) error
	}

	ICFService interface {
		GetFrequentlySearchedByAPIKey(ctx context.Context, apiKey string, cursor *pagination.CursorInfo, limit int) ([]model.KeywordRecommendation, string, error)
		GetCoOccurrenceBasedRecommendations(ctx context.Context, keyword, apiKey string, limit int, cursor *string) ([]model.KeywordRecommendation, int64, *string, error)
		ComputeUserKeywordMatrix(ctx context.Context, userID, apiKey string) (map[string]int64, error)
		GetUserSearchHistory(ctx context.Context, userID, apiKey string, limit int) ([]model.KeywordRecommendation, error)
		ComputeKeywordCoOccurrence(ctx context.Context, apiKey string) error
	}

	IKeywordLoggingService interface {
		LogKeyword(ctx context.Context, keyword, userID, apiKey string, metadata map[string]interface{}) error
		UpdateStats(ctx context.Context, keyword, apiKey string) error
		SyncRecommendations()
	}

	IRecommendationRankingService interface {
		GetRecommendations(ctx context.Context, req model.RecommendationArgs) (*model.RecommendationResponse, error)
		RankRecommendations(ctx context.Context, keyword, userID, apiKey string, cbfRecs, cfRecs []model.KeywordRecommendation) []model.KeywordRecommendation
		ComputeFinalScore(rec model.KeywordRecommendation, cbfWeight, cfWeight, trendingWeight float64) float64
	}
)

var (
	localCBFService                   ICBFService
	localCFService                    ICFService
	localKeywordLoggingService        IKeywordLoggingService
	localRecommendationRankingService IRecommendationRankingService
)

func GetCBFService() ICBFService {
	return localCBFService
}

func GetCFService() ICFService {
	return localCFService
}

func GetKeywordLoggingService() IKeywordLoggingService {
	return localKeywordLoggingService
}

func GetRecommendationRankingService() IRecommendationRankingService {
	return localRecommendationRankingService
}

func InitRecommendationService(
	cbfService ICBFService,
	cfService ICFService,
	keywordLoggingService IKeywordLoggingService,
	recommendationRankingService IRecommendationRankingService,
) {
	localCBFService = cbfService
	localCFService = cfService
	localKeywordLoggingService = keywordLoggingService
	localRecommendationRankingService = recommendationRankingService
}
