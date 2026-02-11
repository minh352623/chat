package pagination

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CursorInfo struct {
	ID        bson.ObjectID `json:"id"`
	CreatedAt time.Time     `json:"created_at"`
}

type CursorInfoForActivities struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type CursorInfoForReels struct {
	ID    string `json:"id"`
	Start int    `json:"int"`
}

type CursorInfoForPlaylistVideos struct {
	ID       bson.ObjectID `json:"id"`
	Position int           `json:"position"`
}

type CursorRequest struct {
	Cursor string `json:"cursor" form:"cursor"`
	Limit  int    `json:"limit" form:"limit"`
}

type CursorResponse struct {
	HasNext    bool   `json:"has_next"`
	NextCursor string `json:"next_cursor,omitempty"`
}

func EncodeCursorForReels(info CursorInfoForReels) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor info: %w", err)
	}
	return base64.URLEncoding.EncodeToString(data), nil
}

func EncodeCursorForPlaylistVideos(info CursorInfoForPlaylistVideos) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor info: %w", err)
	}
	return base64.URLEncoding.EncodeToString(data), nil
}

func EncodeCursorForActivities(info CursorInfoForActivities) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor info: %w", err)
	}
	return base64.URLEncoding.EncodeToString(data), nil
}

func EncodeCursor(info CursorInfo) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor info: %w", err)
	}
	return base64.URLEncoding.EncodeToString(data), nil
}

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
		var infoAct CursorInfoForActivities
		if err := json.Unmarshal(data, &infoAct); err != nil {
			return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
		}

		objectID, err := bson.ObjectIDFromHex(infoAct.ID)
		if err == nil {
			return &CursorInfo{
				ID:        objectID,
				CreatedAt: infoAct.CreatedAt,
			}, nil
		}

		return nil, fmt.Errorf("invalid cursor: the provided hex string is not a valid ObjectID")
	}

	return &info, nil
}

func DecodeReelsCursor(cursor string) (*CursorInfoForReels, error) {
	if cursor == "" {
		return nil, nil
	}
	data, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cursor: %w", err)
	}
	var info CursorInfoForReels
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
	}
	return &info, nil
}

func DecodeCursorForPlaylistVideos(cursor string) (*CursorInfoForPlaylistVideos, error) {
	if cursor == "" {
		return nil, nil
	}
	data, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cursor: %w", err)
	}
	var info CursorInfoForPlaylistVideos
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
	}
	return &info, nil
}

func DecodeActivitiesCursor(cursor string) (*CursorInfoForActivities, error) {
	if cursor == "" {
		return nil, nil
	}
	data, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cursor: %w", err)
	}
	var info CursorInfoForActivities
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
	}
	return &info, nil
}

func BuildCursorFilter(cursorInfo *CursorInfo, additionalFilters bson.M) bson.M {
	cursorFilter := bson.M{}
	filter := bson.M{}

	for k, v := range additionalFilters {
		filter[k] = v
	}

	if cursorInfo != nil {
		cursorFilter["$or"] = []bson.M{
			{"updated_at": bson.M{"$lt": cursorInfo.CreatedAt}},
			{
				"updated_at": cursorInfo.CreatedAt,
				"_id":        bson.M{"$lt": cursorInfo.ID},
			},
		}

		return bson.M{"$and": []bson.M{
			{"$and": []bson.M{
				filter,
			}},
			{"$or": []bson.M{
				{"updated_at": bson.M{"$lt": cursorInfo.CreatedAt}},
				{
					"updated_at": cursorInfo.CreatedAt,
					"_id":        bson.M{"$lt": cursorInfo.ID},
				},
			}},
		}}
	}

	return filter
}

func BuildCursorFilterStringID(cursorInfo *CursorInfoForActivities, additionalFilters bson.M) bson.M {
	filter := bson.M{}
	for k, v := range additionalFilters {
		filter[k] = v
	}
	if cursorInfo != nil {
		filter["$or"] = []bson.M{
			{"updated_at": bson.M{"$lt": cursorInfo.CreatedAt}},
			{
				"updated_at": cursorInfo.CreatedAt,
				"_id":        bson.M{"$lt": cursorInfo.ID},
			},
		}
	}
	return filter
}

func GetDefaultLimit(limit int, defaultLimit, maxLimit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}
