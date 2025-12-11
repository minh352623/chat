package cronjob

import (
	"context"
	"ecom/global"
	"ecom/internal/service/recommendation"

	"go.uber.org/zap"
)

type RecommendationJobInitializer struct {
	cronService ICronjobService
	cbfService  recommendation.ICBFService
	cfService   recommendation.ICFService
}

func NewRecommendationJobInitializer(
	cronService ICronjobService,
	cbfService recommendation.ICBFService,
	cfService recommendation.ICFService,
) *RecommendationJobInitializer {
	return &RecommendationJobInitializer{
		cronService: cronService,
		cbfService:  cbfService,
		cfService:   cfService,
	}
}

func (r *RecommendationJobInitializer) InitializeJobs(apiKey string) {
	jobName := "similarity_matrix_update_" + apiKey
	//spec := "0 */4 * * *"
	spec := "*/5 * * * *"

	r.cronService.AddCronJob(jobName, spec, func() {
		r.updateSimilarityMatrix(apiKey)
	})

	coOccurrenceJobName := "co_occurrence_update_" + apiKey
	//coOccurrenceSpec := "0 */6 * * *"
	coOccurrenceSpec := "*/5 * * * *"

	r.cronService.AddCronJob(coOccurrenceJobName, coOccurrenceSpec, func() {
		r.updateCoOccurrence(apiKey)
	})

	global.Logger.Info("✅ Recommendation jobs initialized",
		zap.String("api_key", apiKey),
		zap.String("similarity_job", jobName),
		zap.String("co_occurrence_job", coOccurrenceJobName),
	)
}

func (r *RecommendationJobInitializer) updateSimilarityMatrix(apiKey string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*60)
	defer cancel()

	global.Logger.Info("🔄 Starting similarity matrix computation",
		zap.String("api_key", apiKey),
	)

	err := r.cbfService.ComputeSimilarityMatrix(ctx, apiKey)
	if err != nil {
		global.Logger.Error("❌ Failed to compute similarity matrix",
			zap.String("api_key", apiKey),
			zap.Error(err),
		)
		return
	}

	global.Logger.Info("✅ Similarity matrix computation completed",
		zap.String("api_key", apiKey),
	)
}

func (r *RecommendationJobInitializer) updateCoOccurrence(apiKey string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*60)
	defer cancel()

	global.Logger.Info("🔄 Starting co-occurrence computation",
		zap.String("api_key", apiKey),
	)

	err := r.cfService.ComputeKeywordCoOccurrence(ctx, apiKey)
	if err != nil {
		global.Logger.Error("❌ Failed to compute co-occurrence",
			zap.String("api_key", apiKey),
			zap.Error(err),
		)
		return
	}

	global.Logger.Info("✅ Co-occurrence computation completed",
		zap.String("api_key", apiKey),
	)
}
