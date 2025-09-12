package vo

import (
	"ecom/internal/model"
	"time"
)

type ActivityType string

const (
	ActivityTypePost ActivityType = "post"
	ActivityTypeChat ActivityType = "chat_room"
)

type ActivityItem struct {
	Type      ActivityType      `json:"type" bson:"-"`
	ID        string            `json:"id" bson:"_id"`
	UpdatedAt time.Time         `json:"updated_at" bson:"updated_at"`
	Post      *model.Post       `json:"post,omitempty" bson:"-"`
	ChatRoom  *ChatRoomResponse `json:"chat_room,omitempty" bson:"-"`
}

type ActivitiesResponse struct {
	Items      []ActivityItem `json:"items"`
	HasNext    bool           `json:"has_next"`
	NextCursor string         `json:"next_cursor,omitempty"`
}
