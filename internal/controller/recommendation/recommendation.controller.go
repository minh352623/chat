package recommendation

import (
	"ecom/internal/service/recommendation"
	"ecom/internal/utils/auth"
	"ecom/pkg/pagination"
	"log"
	"net/http"
	"strconv"

	"ecom/internal/model"
	"ecom/pkg/response"

	"github.com/gin-gonic/gin"
)

var Recommendation = new(RecommendationController)

type RecommendationController struct{}

func NewRecommendationController() *RecommendationController {
	return &RecommendationController{}
}

// GetRecommendations godoc
// @Summary Recommendations
// @Description recommendation that a user is watching a video
// @Tags User - Recommendations
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request query model.RecommendationRequest false "Get recommendations request"
// @Success 200 {object} model.RecommendationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /recommendation [get]
func (rc *RecommendationController) GetRecommendations(c *gin.Context) {
	userInfo, err := auth.BindUserInfo(c)
	if err != nil {
		response.ErrorResponse(c, response.BadRequest, err.Error())
		return
	}
	apiKey := c.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(c, response.BadRequest, "Api key is required")
		return
	}

	var req model.RecommendationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Limit == 0 {
		req.Limit = 10
	}

	if !req.IncludeCBF && !req.IncludeCF && !req.IncludeTrend {
		req.IncludeCBF = true
		req.IncludeCF = true
		//req.IncludeTrend = true
	}

	recommendationArgs := model.RecommendationArgs{
		UserID:       userInfo.Sub.String(),
		APIKey:       apiKey,
		Keyword:      req.Keyword,
		Limit:        req.Limit,
		Cursor:       req.Cursor,
		IncludeCBF:   req.IncludeCBF,
		IncludeCF:    req.IncludeCF,
		IncludeTrend: req.IncludeTrend,
	}

	result, err := recommendation.GetRecommendationRankingService().GetRecommendations(c, recommendationArgs)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	var res []map[string]interface{}

	for _, rec := range result.AllRecommendations {
		res = append(res, map[string]interface{}{
			"keyword": rec.Keyword,
			"score":   rec.Score,
		})
	}

	response.SuccessResponse(c, http.StatusOK, map[string]interface{}{
		"all_recommendations": res,
		"requested_at":        result.RequestedAt,
		"next_cursor":         result.NextCursor,
		"has_next":            result.HasNext,
		"total":               result.Total,
	})
}

// GetCBFRecommendations godoc
// @Summary CBF Recommendations
// @Description recommendation that a user is watching a video
// @Tags User - Recommendations
// @Accept json
// @Produce json
// @Security bearerToken
// @Param keyword query string true "Keyword"
// @Param api_key query string true "Api key"
// @Success 200 {object} []model.KeywordRecommendation
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /recommendation/cbf [get]
func (rc *RecommendationController) GetCBFRecommendations(c *gin.Context) {
	keyword := c.Query("keyword")
	apiKey := c.Query("api_key")
	limit := 10

	if keyword == "" || apiKey == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "keyword and api_key are required")
		return
	}

	recs, _, err := recommendation.GetCBFService().GetRelatedKeywords(c, keyword, apiKey, limit, nil)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(c, http.StatusOK, gin.H{
		"keyword":             keyword,
		"recommendations":     recs,
		"recommendation_type": "content_based",
	})
}

// GetCFRecommendations godoc
// @Summary CF Recommendations
// @Description recommendation that a user is watching a video
// @Tags User - Recommendations
// @Accept json
// @Produce json
// @Security bearerToken
// @Param keyword query string true "Keyword"
// @Param api_key query string true "Api key"
// @Param cursor query string false "Cursor"
// @Param limit query string false "Limit"
// @Success 200 {object} []model.KeywordRecommendation
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /recommendation/cf [get]
func (rc *RecommendationController) GetCFRecommendations(c *gin.Context) {
	keyword := c.Query("keyword")
	apiKey := c.Query("api_key")
	cursor := c.Query("cursor")
	limit := c.Query("limit")
	limitInt, _ := strconv.Atoi(limit)

	if limit == "" {
		limitInt = 10
	}

	if keyword == "" || apiKey == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "keyword and api_key are required")
		return
	}

	recs, total, nextCursor, err := recommendation.GetCFService().GetCoOccurrenceBasedRecommendations(c, keyword, apiKey, limitInt, &cursor)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(c, http.StatusOK, gin.H{
		"keyword":             keyword,
		"recommendations":     recs,
		"next_cursor":         nextCursor,
		"has_next":            nextCursor != nil,
		"total":               total,
		"recommendation_type": "collaborative_filtering",
	})
}

// GetTrendingKeywords godoc
// @Summary Trending Keywords
// @Description recommendation that a user is watching a video
// @Tags User - Recommendations
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param search query string false "Search"
// @Param limit query int false "Limit"
// @Param cursor query string false "Cursor"
// @Success 200 {object} []model.KeywordRecommendation
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /recommendation/trending [get]
func (rc *RecommendationController) GetTrendingKeywords(c *gin.Context) {
	apiKey := c.Query("api_key")
	cursor := c.Query("cursor")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if apiKey == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "api_key is required")
		return
	}

	var cursorInfo *pagination.CursorInfo
	var err error
	if cursor != "" {
		cursorInfo, err = pagination.DecodeCursor(cursor)
		if err != nil {
			log.Printf("Invalid cursor: %v", err)
			response.ErrorResponse(c, http.StatusBadRequest, "invalid cursor")
			return
		}
	}

	recs, nextCursor, err := recommendation.GetCFService().GetFrequentlySearchedByAPIKey(c, apiKey, cursorInfo, limit)
	//res, _ := recommendation.GetCBFService().GenerateSimilarities(c, search, apiKey)
	if err != nil {
		response.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	for idx, rc := range recs {
		recs[idx] = model.KeywordRecommendation{
			Keyword: rc.Keyword,
			Score:   rc.Score,
		}
	}

	responseData := gin.H{
		"trending_keywords": recs,
		"has_next":          nextCursor != "",
	}

	if nextCursor != "" {
		responseData["next_cursor"] = nextCursor
	}

	response.SuccessResponse(c, http.StatusOK, responseData)
}

// GetUserSearchHistory godoc
// @Summary User Search History
// @Description recommendation that a user is watching a video
// @Tags User - Recommendations
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Success 200 {object} []model.KeywordRecommendation
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /recommendation/user-search-history [get]
func (rc *RecommendationController) GetUserSearchHistory(c *gin.Context) {
	userInfo, err := auth.BindUserInfo(c)
	if err != nil {
		response.ErrorResponse(c, response.BadRequest, err.Error())
		return
	}
	userID := userInfo.Sub.String()
	apiKey := c.Query("api_key")
	limit := 10

	if userID == "" || apiKey == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "user_id and api_key are required")
		return
	}

	recs, err := recommendation.GetCFService().GetUserSearchHistory(c, userID, apiKey, limit)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(c, http.StatusOK, gin.H{
		"user_id":        userID,
		"search_history": recs,
	})
}
