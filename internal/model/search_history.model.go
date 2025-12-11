package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type SearchHistoryType string

const (
	ReelSearchHistoryType SearchHistoryType = "reel"
)

type SearchHistory struct {
	ID         bson.ObjectID          `bson:"_id,omitempty" json:"id"`
	UserID     string                 `bson:"user_id" json:"user_id"`
	APIKey     string                 `bson:"api_key" json:"api_key"`
	Query      string                 `bson:"query" json:"query"`
	SearchType SearchHistoryType      `bson:"search_type" json:"search_type"`
	Metadata   map[string]interface{} `bson:"metadata,omitempty" json:"metadata"`
	CreatedAt  time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time              `bson:"updated_at" json:"updated_at"`
}

type SearchHistoryFilter struct {
	UserID     string
	SearchType *SearchHistoryType
	FromDate   *time.Time
	ToDate     *time.Time
	Limit      int64
	Offset     int64
}

type SearchHistoryResponse struct {
	ID        string                 `json:"id"`
	Query     string                 `json:"query"`
	Type      SearchHistoryType      `json:"type"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

type SearchHistoryCursorResponse struct {
	History []SearchHistoryResponse `json:"history"`
	Cursor  string                  `json:"cursor"`
	Total   int64                   `json:"total"`
	HasNext bool                    `json:"has_next"`
}

type SearchHistoryListResponse struct {
	Data  []SearchHistoryResponse `json:"data"`
	Total int64                   `json:"total"`
	Page  int64                   `json:"page"`
	Size  int64                   `json:"size"`
}

type RecordSearchRequest struct {
	Query    string                 `json:"query" binding:"required"`
	Type     SearchHistoryType      `json:"type" binding:"required"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}
