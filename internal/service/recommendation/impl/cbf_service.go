package impl

import (
	"context"
	"ecom/internal/service/recommendation"
	"math"
	"sort"

	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/utils"
)

type CBFService struct {
	keywordStatsRepo     repo.IKeywordStatsRepository
	keywordRelationRepo  repo.IKeywordRelationRepository
	similarityMatrixRepo repo.ISimilarityMatrixRepository
	textProcessor        *utils.TextProcessor
}

func NewCBFService(
	keywordStatsRepo repo.IKeywordStatsRepository,
	keywordRelationRepo repo.IKeywordRelationRepository,
	similarityMatrixRepo repo.ISimilarityMatrixRepository,
) recommendation.ICBFService {
	return &CBFService{
		keywordStatsRepo:     keywordStatsRepo,
		keywordRelationRepo:  keywordRelationRepo,
		similarityMatrixRepo: similarityMatrixRepo,
		textProcessor:        utils.NewTextProcessor(),
	}
}

func (s *CBFService) GenerateSimilarities(ctx context.Context, keyword string, apiKey string) ([]model.KeywordRelation, error) {
	keywordStats, err := s.keywordStatsRepo.GetByKeywordAndAPIKey(ctx, keyword, apiKey)
	if err != nil {
		return nil, err
	}
	if keywordStats == nil {
		return []model.KeywordRelation{}, nil
	}

	allKeywords, err := s.keywordStatsRepo.GetTopKeywordsByAPIKey(ctx, apiKey, nil, 500)
	if err != nil {
		return nil, err
	}

	var relations []model.KeywordRelation

	tokens1 := s.textProcessor.Tokenize(keyword)
	for _, token := range tokens1 {
		tokens1 = append(tokens1, s.textProcessor.SimpleStem(token))
	}

	for _, kw := range allKeywords {
		if kw.Keyword == keyword {
			continue
		}

		tokens2 := s.textProcessor.Tokenize(kw.Keyword)
		for _, token := range tokens2 {
			tokens2 = append(tokens2, s.textProcessor.SimpleStem(token))
		}

		similarity := s.computeKeywordSimilarity(tokens1, tokens2)

		if similarity >= utils.CosineSimilarityThreshold {
			relation := model.KeywordRelation{
				Keyword1:        keyword,
				Keyword2:        kw.Keyword,
				SimilarityScore: similarity,
				Type:            "semantic",
				APIKey:          apiKey,
			}

			err := s.keywordRelationRepo.UpdateOrCreate(ctx, keyword, kw.Keyword, apiKey, similarity)
			if err != nil {
				continue
			}

			relations = append(relations, relation)
		}
	}

	sort.Slice(relations, func(i, j int) bool {
		return relations[i].SimilarityScore > relations[j].SimilarityScore
	})

	neighbors := make(map[string]float64)
	for _, rel := range relations {
		neighbors[rel.Keyword2] = rel.SimilarityScore
	}

	err = s.similarityMatrixRepo.UpdateOrCreate(ctx, keyword, apiKey, neighbors)
	if err != nil {
		return nil, err
	}

	return relations, nil
}

func (s *CBFService) GetRelatedKeywords(ctx context.Context, keyword, apiKey string, limit int) ([]model.KeywordRecommendation, error) {
	matrix, err := s.similarityMatrixRepo.GetByKeyword(ctx, keyword, apiKey)
	if err != nil {
		return nil, err
	}

	var recommendations []model.KeywordRecommendation

	if matrix != nil && len(matrix.Neighbors) > 0 {
		for kw, score := range matrix.Neighbors {
			recommendations = append(recommendations, model.KeywordRecommendation{
				Keyword:  kw,
				Score:    score,
				CBFScore: score,
				Reason:   "Semantic similarity",
			})
		}
	}

	if len(recommendations) < limit {
		relations, err := s.keywordRelationRepo.GetRelatedKeywords(ctx, keyword, apiKey, int64(limit*2))
		if err != nil {
			return nil, err
		}

		seen := make(map[string]bool)
		for _, rec := range recommendations {
			seen[rec.Keyword] = true
		}

		for _, rel := range relations {
			relatedKw := rel.Keyword2
			if rel.Keyword1 == keyword {
				relatedKw = rel.Keyword2
			} else {
				relatedKw = rel.Keyword1
			}

			if !seen[relatedKw] {
				recommendations = append(recommendations, model.KeywordRecommendation{
					Keyword:  relatedKw,
					Score:    rel.SimilarityScore,
					CBFScore: rel.SimilarityScore,
					Reason:   "Related keyword",
				})
				seen[relatedKw] = true
			}
		}
	}

	s.textProcessor.SortKeywordsByScore(convertRecToMap(recommendations))

	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

func (s *CBFService) ComputeSimilarityMatrix(ctx context.Context, apiKey string) error {
	keywords, err := s.keywordStatsRepo.GetTopKeywordsByAPIKey(ctx, apiKey, nil, 1000)
	if err != nil {
		return err
	}

	for _, kw := range keywords {
		_, err := s.GenerateSimilarities(ctx, kw.Keyword, apiKey)
		if err != nil {
			continue
		}
	}

	return nil
}

func (s *CBFService) UpdateSimilarities(ctx context.Context, keyword, apiKey string) error {
	_, err := s.GenerateSimilarities(ctx, keyword, apiKey)
	return err
}

func (s *CBFService) computeKeywordSimilarity(tokens1, tokens2 []string) float64 {
	freq1 := s.textProcessor.ComputeTokenFrequency(tokens1)
	freq2 := s.textProcessor.ComputeTokenFrequency(tokens2)

	cosineSim := s.textProcessor.CosineSimilarity(freq1, freq2)

	ngramSim := s.textProcessor.JaccardSimilarity(
		s.textProcessor.GenerateNGrams(tokens1, utils.NGramSize),
		s.textProcessor.GenerateNGrams(tokens2, utils.NGramSize),
	)

	combinedSim := (cosineSim * 0.6) + (ngramSim * 0.4)

	return math.Min(combinedSim, 1.0)
}

func convertRecToMap(recs []model.KeywordRecommendation) map[string]float64 {
	result := make(map[string]float64)
	for _, rec := range recs {
		result[rec.Keyword] = rec.Score
	}
	return result
}
