package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/recommendation"
	"ecom/pkg/pagination"
	"fmt"
	"math"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CFService struct {
	keywordStatsRepo    repo.IKeywordStatsRepository
	keywordRelationRepo repo.IKeywordRelationRepository
	userProfileRepo     repo.IUserProfileRepository
	searchHistoryRepo   repo.ISearchHistoryRepository
}

func NewCFService(
	keywordStatsRepo repo.IKeywordStatsRepository,
	keywordRelationRepo repo.IKeywordRelationRepository,
	userProfileRepo repo.IUserProfileRepository,
	searchHistoryRepo repo.ISearchHistoryRepository,
) recommendation.ICFService {
	return &CFService{
		keywordStatsRepo:    keywordStatsRepo,
		keywordRelationRepo: keywordRelationRepo,
		userProfileRepo:     userProfileRepo,
		searchHistoryRepo:   searchHistoryRepo,
	}
}

func (s *CFService) GetFrequentlySearchedByAPIKey(ctx context.Context, apiKey string, cursor *pagination.CursorInfo, limit int) ([]model.KeywordRecommendation, string, error) {
	keywords, err := s.keywordStatsRepo.GetTopKeywordsByAPIKey(ctx, apiKey, cursor, int64(limit+1))
	if err != nil {
		return nil, "", err
	}

	hasMore := len(keywords) > limit
	if hasMore {
		keywords = keywords[:limit]
	}

	recommendations := make([]model.KeywordRecommendation, len(keywords))

	if len(keywords) > 0 {
		for i, kw := range keywords {
			if i >= limit {
				break
			}

			score := s.computePopularityScore(kw.TotalSearches, kw.UniqueUsers)
			recommendations = append(recommendations, model.KeywordRecommendation{
				Keyword:       kw.Keyword,
				Score:         score,
				CFScore:       score,
				Frequency:     kw.TotalSearches,
				TrendingScore: score,
				Reason:        "Popular in your group",
			})
		}
	}

	var nextCursor string
	if hasMore && len(keywords) > 0 {
		lastKeyword := keywords[len(keywords)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastKeyword.ID,
			CreatedAt: lastKeyword.UpdatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	return recommendations, nextCursor, nil
}

func (s *CFService) GetCoOccurrenceBasedRecommendations(ctx context.Context, keyword, apiKey string, limit int, cursor *string) ([]model.KeywordRecommendation, int64, *string, error) {
	relations, _, _, err := s.keywordRelationRepo.GetRelatedKeywords(ctx, keyword, apiKey, int64(limit*2), cursor)
	if err != nil {
		return nil, 0, nil, err
	}

	var (
		recommendations []model.KeywordRecommendation
	)
	seen := make(map[string]bool)

	for _, rel := range relations {
		relatedKw := rel.Keyword2
		if rel.Keyword1 == keyword {
			relatedKw = rel.Keyword2
		} else {
			isIncludeKeyword := strings.Contains(strings.ToLower(strings.TrimSpace(relatedKw)), strings.ToLower(strings.TrimSpace(keyword)))
			if !isIncludeKeyword {
				relatedKw = rel.Keyword1
			}
		}

		if !seen[relatedKw] && relatedKw != keyword {
			coOccScore := s.computeCoOccurrenceScore(rel.CoOccurrences, rel.SimilarityScore)
			recommendations = append(recommendations, model.KeywordRecommendation{
				Keyword:   relatedKw,
				Score:     coOccScore,
				CFScore:   coOccScore,
				Frequency: rel.CoOccurrences,
				//Reason:    "Frequently searched together",
			})
			seen[relatedKw] = true
		}
	}

	return recommendations, 0, nil, nil
}

func (s *CFService) ComputeUserKeywordMatrix(ctx context.Context, userID, apiKey string) (map[string]int64, error) {
	profile, err := s.userProfileRepo.GetByUserID(ctx, userID, apiKey)
	if err != nil {
		return nil, err
	}

	keywordFreq := make(map[string]int64)

	if profile != nil {
		for _, kw := range profile.SearchKeywords {
			keywordFreq[kw]++
		}
	}

	return keywordFreq, nil
}

func (s *CFService) GetUserSearchHistory(ctx context.Context, userID, apiKey string, limit int) ([]model.KeywordRecommendation, error) {
	filter := model.SearchHistoryFilter{
		UserID: userID,
		Limit:  int64(limit * 2),
		Offset: 0,
	}

	extraFilter := &bson.M{
		"api_key": apiKey,
	}

	histories, _, err := s.searchHistoryRepo.List(ctx, filter, extraFilter)
	if err != nil {
		return nil, err
	}

	keywordFreq := make(map[string]int64)
	for _, history := range histories {
		keywordFreq[history.Query]++
	}

	var recommendations []model.KeywordRecommendation
	for keyword, freq := range keywordFreq {
		recommendations = append(recommendations, model.KeywordRecommendation{
			Keyword:   keyword,
			Score:     float64(freq),
			CFScore:   float64(freq),
			Frequency: freq,
			Reason:    "Your search history",
		})
	}

	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

func (s *CFService) processSearchHistoryBatch(ctx context.Context, histories []model.SearchHistory, apiKey string) error {
	coOccurrences := make(map[string]map[string]int)

	for _, history := range histories {
		query := strings.TrimSpace(history.Query)
		if query == "" {
			continue
		}

		keywords := strings.Fields(query)
		if len(keywords) < 2 {
			continue
		}

		for i := 0; i < len(keywords); i++ {
			kw1 := strings.ToLower(keywords[i])
			if coOccurrences[kw1] == nil {
				coOccurrences[kw1] = make(map[string]int)
			}

			for j := i + 1; j < len(keywords); j++ {
				kw2 := strings.ToLower(keywords[j])
				coOccurrences[kw1][kw2]++
				if coOccurrences[kw2] == nil {
					coOccurrences[kw2] = make(map[string]int)
				}
				coOccurrences[kw2][kw1]++
			}
		}
	}

	for kw1, related := range coOccurrences {
		for kw2, count := range related {
			if kw1 >= kw2 {
				continue
			}
			if err := s.keywordRelationRepo.UpdateOrCreate(ctx, kw1, kw2, apiKey, float64(count)); err != nil {
				return fmt.Errorf("failed to update co-occurrence for %s-%s: %w", kw1, kw2, err)
			}
		}
	}

	return nil
}

func (s *CFService) ComputeKeywordCoOccurrence(ctx context.Context, apiKey string) error {
	total, err := s.searchHistoryRepo.TotalSearchHistory(ctx, apiKey)
	if err != nil {
		return fmt.Errorf("failed to get total search history: %w", err)
	}

	batchSize := int64(500)
	totalBatches := (total + batchSize - 1) / batchSize

	for i := int64(0); i < totalBatches; i++ {
		offset := i * batchSize

		filter := model.SearchHistoryFilter{
			Limit:  batchSize,
			Offset: offset,
		}

		searchHistories, _, err := s.searchHistoryRepo.List(ctx, filter, &bson.M{"api_key": apiKey})
		if err != nil {
			return fmt.Errorf("failed to get search history batch %d: %w", i+1, err)
		}

		if err := s.processSearchHistoryBatch(ctx, searchHistories, apiKey); err != nil {
			return fmt.Errorf("failed to process batch %d: %w", i+1, err)
		}
	}

	return nil
}

func (s *CFService) computePopularityScore(totalSearches, uniqueUsers int64) float64 {
	if totalSearches == 0 {
		return 0.0
	}

	frequencyScore := math.Log(float64(totalSearches) + 1)

	userDiversityScore := 1.0
	if totalSearches > 0 {
		userDiversityScore = float64(uniqueUsers) / float64(totalSearches)
	}

	maxFreqScore := math.Log(10000.0)

	return (frequencyScore / maxFreqScore * 0.6) + (userDiversityScore * 0.4)
}

func (s *CFService) computeCoOccurrenceScore(coOccurrences int64, similarity float64) float64 {
	coOccScore := math.Log(float64(coOccurrences+1)) / math.Log(10.0)
	return (coOccScore * 0.6) + (similarity * 0.4)
}
