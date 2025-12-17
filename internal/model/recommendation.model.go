package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type KeywordStats struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Keyword         string        `bson:"keyword" json:"keyword"`
	APIKey          string        `bson:"api_key" json:"api_key"`
	TotalSearches   int64         `bson:"total_searches" json:"total_searches"`
	UniqueUsers     int64         `bson:"unique_users" json:"unique_users"`
	LastSearchedAt  time.Time     `bson:"last_searched_at" json:"last_searched_at"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updated_at"`
	TFIDFScore      float64       `bson:"tfidf_score,omitempty" json:"tfidf_score,omitempty"`
	PopularityScore float64       `bson:"popularity_score,omitempty" json:"popularity_score,omitempty"`
}

type UserProfile struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID         string        `bson:"user_id" json:"user_id"`
	APIKey         string        `bson:"api_key" json:"api_key"`
	TotalSearches  int64         `bson:"total_searches" json:"total_searches"`
	SearchKeywords []string      `bson:"search_keywords" json:"search_keywords"`
	LastSearchedAt time.Time     `bson:"last_searched_at" json:"last_searched_at"`
	CreatedAt      time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updated_at"`
}

type APIKeyCluster struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	APIKey         string        `bson:"api_key" json:"api_key"`
	TotalUsers     int64         `bson:"total_users" json:"total_users"`
	TotalSearches  int64         `bson:"total_searches" json:"total_searches"`
	PopularKeyword []string      `bson:"popular_keyword" json:"popular_keyword"`
	CreatedAt      time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updated_at"`
}

type KeywordRelation struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Keyword1        string        `bson:"keyword1" json:"keyword1"`
	Keyword2        string        `bson:"keyword2" json:"keyword2"`
	SimilarityScore float64       `bson:"similarity_score" json:"similarity_score"`
	CoOccurrences   int64         `bson:"co_occurrences" json:"co_occurrences"`
	Type            string        `bson:"type" json:"type"`
	APIKey          string        `bson:"api_key" json:"api_key"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updated_at"`
}

type KeywordSimilarityMatrix struct {
	ID        bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	Keyword   string             `bson:"keyword" json:"keyword"`
	Neighbors map[string]float64 `bson:"neighbors" json:"neighbors"`
	APIKey    string             `bson:"api_key" json:"api_key"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type UserKeywordMatrix struct {
	ID          bson.ObjectID    `bson:"_id,omitempty" json:"id"`
	UserID      string           `bson:"user_id" json:"user_id"`
	APIKey      string           `bson:"api_key" json:"api_key"`
	KeywordFreq map[string]int64 `bson:"keyword_freq" json:"keyword_freq"`
	CreatedAt   time.Time        `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time        `bson:"updated_at" json:"updated_at"`
}

type KeywordRecommendation struct {
	Keyword       string  `json:"keyword"`
	Score         float64 `json:"score"`
	Reason        string  `json:"reason"`
	CBFScore      float64 `json:"cbf_score,omitempty"`
	CFScore       float64 `json:"cf_score,omitempty"`
	TrendingScore float64 `json:"trending_score,omitempty"`
	Recency       float64 `json:"recency,omitempty"`
	Frequency     int64   `json:"frequency,omitempty"`
}

type RecommendationRequest struct {
	Keyword      string  `form:"keyword" binding:"required"`
	Limit        int     `form:"limit"`
	Cursor       *string `form:"cursor"`
	IncludeCBF   bool    `form:"include_cbf"`
	IncludeCF    bool    `form:"include_cf"`
	IncludeTrend bool    `form:"include_trend"`
}

type RecommendationArgs struct {
	Keyword      string  `json:"keyword" binding:"required"`
	UserID       string  `json:"user_id" binding:"required"`
	APIKey       string  `json:"api_key" binding:"required"`
	Limit        int     `json:"limit"`
	Cursor       *string `json:"cursor"`
	IncludeCBF   bool    `json:"include_cbf"`
	IncludeCF    bool    `json:"include_cf"`
	IncludeTrend bool    `json:"include_trend"`
}

type RecommendationResponse struct {
	Keyword            string                  `json:"keyword"`
	CBFRecommendations []KeywordRecommendation `json:"cbf_recommendations,omitempty"`
	CFRecommendations  []KeywordRecommendation `json:"cf_recommendations,omitempty"`
	TrendingKeywords   []KeywordRecommendation `json:"trending_keywords,omitempty"`
	AllRecommendations []KeywordRecommendation `json:"all_recommendations"`
	RequestedAt        time.Time               `json:"requested_at"`
	NextCursor         *string                 `json:"next_cursor,omitempty"`
	HasNext            bool                    `json:"has_next"`
	Total              int64                   `json:"total"`
}

type KeywordTokens struct {
	Keyword string   `json:"keyword"`
	Tokens  []string `json:"tokens"`
	Stemmed []string `json:"stemmed"`
	NGrams  []string `json:"n_grams"`
}

type KeywordEmbedding struct {
	Keyword   string    `json:"keyword"`
	Vector    []float64 `json:"vector"`
	Dimension int       `json:"dimension"`
}
