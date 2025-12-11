package recommendation

import (
	"ecom/internal/controller/recommendation"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type RecommendationRouter struct{}

func (rcmd *RecommendationRouter) InitRecommendationRoutes(Router *gin.RouterGroup) {
	rcmdRouter := Router.Group("recommendation")
	rcmdRouter.Use(middlewares.JwtAuthMiddleware())
	{
		// Combined recommendations
		rcmdRouter.POST("", recommendation.Recommendation.GetRecommendations)

		// Content-based filtering
		rcmdRouter.GET("/cbf", recommendation.Recommendation.GetCBFRecommendations)

		// Collaborative filtering
		rcmdRouter.GET("/cf", recommendation.Recommendation.GetCFRecommendations)

		// Trending keywords
		rcmdRouter.GET("/trending", recommendation.Recommendation.GetTrendingKeywords)

		// User search history
		rcmdRouter.GET("/user-history", recommendation.Recommendation.GetUserSearchHistory)
	}
}
