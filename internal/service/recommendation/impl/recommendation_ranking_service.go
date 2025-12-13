package impl

import (
	"context"
	"ecom/internal/service/recommendation"
	"math"
	"sort"
	"time"

	"ecom/internal/model"
	"ecom/internal/repo"
)

type RecommendationRankingService struct {
	cbfService        recommendation.ICBFService
	cfService         recommendation.ICFService
	keywordStatsRepo  repo.IKeywordStatsRepository
	userProfileRepo   repo.IUserProfileRepository
	searchHistoryRepo repo.ISearchHistoryRepository
}

func NewRecommendationRankingService(
	cbfService recommendation.ICBFService,
	cfService recommendation.ICFService,
	keywordStatsRepo repo.IKeywordStatsRepository,
	userProfileRepo repo.IUserProfileRepository,
	searchHistoryRepo repo.ISearchHistoryRepository,
) recommendation.IRecommendationRankingService {
	//cronService := cronjob.NewCronjobService()
	//apiKey := "CTUSTAGE"
	//jobName1 := "similarity_matrix_update_" + apiKey
	//cronService.AddInterval(jobName1, 3*1000, func() {
	//	err := cbfService.ComputeSimilarityMatrix(context.Background(), apiKey)
	//	if err != nil {
	//		global.Logger.Error("❌ Failed to compute co-occurrence",
	//			zap.String("api_key", apiKey),
	//			zap.Error(err),
	//		)
	//	}
	//	fmt.Print(jobName1)
	//})
	//
	//jobName2 := "co_occurrence_update_" + apiKey
	//cronService.AddInterval(jobName2, 3*1000, func() {
	//	err := cfService.ComputeKeywordCoOccurrence(context.Background(), apiKey)
	//	if err != nil {
	//		global.Logger.Error("❌ Failed to compute co-occurrence",
	//			zap.String("api_key", apiKey),
	//			zap.Error(err),
	//		)
	//	}
	//	fmt.Print(jobName2)
	//})
	return &RecommendationRankingService{
		cbfService:        cbfService,
		cfService:         cfService,
		keywordStatsRepo:  keywordStatsRepo,
		userProfileRepo:   userProfileRepo,
		searchHistoryRepo: searchHistoryRepo,
	}
}

func (s *RecommendationRankingService) GetRecommendations(ctx context.Context, req model.RecommendationArgs) (*model.RecommendationResponse, error) {
	limit := req.Limit
	if limit == 0 || limit > 50 {
		limit = 10
	}

	response := &model.RecommendationResponse{
		Keyword:     req.Keyword,
		RequestedAt: time.Now(),
	}

	var cbfRecs, cfRecs, trendingRecs []model.KeywordRecommendation
	var err error

	if req.IncludeCBF {
		cbfRecs, err = s.cbfService.GetRelatedKeywords(ctx, req.Keyword, req.APIKey, limit)
		if err != nil {
			cbfRecs = []model.KeywordRecommendation{}
		}
		response.CBFRecommendations = cbfRecs
	}

	if req.IncludeCF {
		cfRecs, err = s.cfService.GetCoOccurrenceBasedRecommendations(ctx, req.Keyword, req.APIKey, limit)
		if err != nil {
			cfRecs = []model.KeywordRecommendation{}
		}

		trendingRecs, _, err := s.cfService.GetFrequentlySearchedByAPIKey(ctx, req.APIKey, nil, limit)
		if err != nil {
			trendingRecs = []model.KeywordRecommendation{}
		}
		response.CFRecommendations = cfRecs
		response.TrendingKeywords = trendingRecs
	}

	if req.IncludeTrend && len(trendingRecs) == 0 {
		trendingRecs, _, err = s.cfService.GetFrequentlySearchedByAPIKey(ctx, req.APIKey, nil, limit)
		if err != nil {
			trendingRecs = []model.KeywordRecommendation{}
		}
		response.TrendingKeywords = trendingRecs
	}

	finalRecs := s.RankRecommendations(ctx, req.Keyword, req.UserID, req.APIKey, cbfRecs, cfRecs)
	response.AllRecommendations = finalRecs

	return response, nil
}

func (s *RecommendationRankingService) RankRecommendations(ctx context.Context, keyword, userID, apiKey string, cbfRecs, cfRecs []model.KeywordRecommendation) []model.KeywordRecommendation {
	recMap := make(map[string]*model.KeywordRecommendation)

	for i := range cbfRecs {
		rec := cbfRecs[i]
		if _, exists := recMap[rec.Keyword]; !exists {
			recMap[rec.Keyword] = &rec
		} else {
			recMap[rec.Keyword].CBFScore = rec.CBFScore
		}
	}

	for i := range cfRecs {
		rec := cfRecs[i]
		if existing, exists := recMap[rec.Keyword]; exists {
			existing.CFScore = rec.CFScore
			existing.Score = (existing.CBFScore * 0.6) + (rec.CFScore * 0.4)
		} else {
			recMap[rec.Keyword] = &rec
		}
	}

	keywordStats, _ := s.keywordStatsRepo.GetByKeywordAndAPIKey(ctx, keyword, apiKey)
	userProfile, _ := s.userProfileRepo.GetByUserID(ctx, userID, apiKey)

	for kw, rec := range recMap {
		recencyScore := s.computeRecencyScore(keywordStats)
		personalRelevanScore := 0.0

		if userProfile != nil {
			for _, pKw := range userProfile.SearchKeywords {
				if pKw == kw {
					personalRelevanScore = 0.8
					break
				}
			}
		}

		rec.Recency = recencyScore

		if rec.CBFScore == 0 && rec.CFScore != 0 {
			rec.Score = rec.CFScore * 0.9
		} else if rec.CFScore == 0 && rec.CBFScore != 0 {
			rec.Score = rec.CBFScore * 0.9
		} else {
			rec.Score = (rec.CBFScore*0.4 + rec.CFScore*0.4 + recencyScore*0.1 + personalRelevanScore*0.1)
		}
	}

	var allRecs []model.KeywordRecommendation
	for _, rec := range recMap {
		allRecs = append(allRecs, *rec)
	}

	sort.Slice(allRecs, func(i, j int) bool {
		return allRecs[i].Score > allRecs[j].Score
	})

	maxRec := 10
	if len(allRecs) > maxRec {
		allRecs = allRecs[:maxRec]
	}

	return allRecs
}

func (s *RecommendationRankingService) ComputeFinalScore(rec model.KeywordRecommendation, cbfWeight, cfWeight, trendingWeight float64) float64 {
	totalWeight := cbfWeight + cfWeight + trendingWeight
	if totalWeight == 0 {
		totalWeight = 1
	}

	score := (rec.CBFScore * cbfWeight / totalWeight) +
		(rec.CFScore * cfWeight / totalWeight) +
		(rec.TrendingScore * trendingWeight / totalWeight)

	return math.Min(score, 1.0)
}

func (s *RecommendationRankingService) computeRecencyScore(stats *model.KeywordStats) float64 {
	if stats == nil {
		return 0.0
	}

	now := time.Now()
	hoursSinceLastSearch := now.Sub(stats.LastSearchedAt).Hours()

	recencyHours := 24 * 7
	if hoursSinceLastSearch > float64(recencyHours) {
		return 0.0
	}

	return 1.0 - (hoursSinceLastSearch / float64(recencyHours))
}
