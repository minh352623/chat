package pagination

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// CursorInfo contains information for cursor-based pagination
type CursorInfo struct {
	ID        bson.ObjectID `json:"id"`
	CreatedAt time.Time     `json:"created_at"`
}

// CursorRequest represents cursor pagination request parameters
type CursorRequest struct {
	Cursor string `json:"cursor" form:"cursor"`
	Limit  int    `json:"limit" form:"limit"`
}

// CursorResponse represents cursor pagination response
type CursorResponse struct {
	HasNext    bool   `json:"has_next"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// EncodeCursor encodes cursor information to base64 string
func EncodeCursor(info CursorInfo) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor info: %w", err)
	}
	return base64.URLEncoding.EncodeToString(data), nil
}

// DecodeCursor decodes base64 cursor string to cursor information
func DecodeCursor(cursor string) (*CursorInfo, error) {
	if cursor == "" {
		return nil, nil
	}

	data, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cursor: %w", err)
	}

	var info CursorInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
	}

	return &info, nil
}

// BuildCursorFilter builds MongoDB filter for cursor-based pagination
func BuildCursorFilter(cursorInfo *CursorInfo, additionalFilters bson.M) bson.M {
	filter := bson.M{}

	// Copy additional filters
	for k, v := range additionalFilters {
		filter[k] = v
	}

	// Add cursor filter if provided
	if cursorInfo != nil {
		filter["$or"] = []bson.M{
			{"created_at": bson.M{"$lt": cursorInfo.CreatedAt}},
			{
				"created_at": cursorInfo.CreatedAt,
				"_id":        bson.M{"$lt": cursorInfo.ID},
			},
		}
	}

	return filter
}

// GetDefaultLimit returns default limit if not provided or invalid
func GetDefaultLimit(limit int, defaultLimit, maxLimit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}
