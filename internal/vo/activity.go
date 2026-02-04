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
	Category        ActivityType             `json:"category" bson:"-" binding:"omitempty"`
	ID              string                   `json:"id" bson:"_id" binding:"omitempty"`
	UpdatedAt       time.Time                `json:"updated_at" bson:"updated_at" binding:"omitempty"`
	CreatedAt       time.Time                `json:"created_at" bson:"created_at" binding:"omitempty"`
	Title           string                   `json:"title" bson:"title" binding:"omitempty"`
	Name            string                   `json:"name" bson:"name" binding:"omitempty"`
	Description     string                   `json:"description" bson:"description" binding:"omitempty"`
	Media           []model.Media            `json:"media" bson:"media" binding:"omitempty"`
	Type            model.PostTypes          `json:"type" bson:"type" binding:"omitempty"`
	Info            string                   `json:"info" bson:"info" binding:"omitempty"`
	Value           string                   `json:"value" bson:"value" binding:"omitempty"`
	OwnerID         string                   `bson:"owner_id" json:"owner_id" binding:"omitempty"`
	Owner           *model.AuthorBaseInfoDto `bson:"owner" json:"owner" binding:"omitempty"`
	Content         string                   `bson:"content" json:"content" binding:"omitempty"`
	Sound           string                   `json:"sound,omitempty"`
	NotificationID  string                   `json:"notification_id,omitempty"`
	Likes           int                      `bson:"likes" json:"likes" binding:"omitempty"`
	Tags            []string                 `json:"tags" bson:"tags" binding:"omitempty"`
	Status          model.PostStatus         `bson:"status" json:"status" binding:"omitempty"`
	Participants    []string                 `json:"participants" bson:"participants" binding:"omitempty"`
	IsAllowComment  bool                     `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty"`
	MessageNewCount int                      `json:"message_new_count" bson:"message_new_count" binding:"omitempty"`
	LastMessage     *model.Message           `json:"last_message" bson:"last_message" binding:"omitempty"`
	Members         []*RoleDto               `json:"members" bson:"members" binding:"omitempty"`
	TotalComments   int                      `bson:"total_comments" json:"total_comments" binding:"omitempty"`
	Liked           bool                     `json:"liked" binding:"omitempty"`
	IsRead          bool                     `json:"is_read" binding:"omitempty"`
	// Group room specific fields
	RoomType          int    `json:"room_type" bson:"room_type"`
	JoinMode          int    `json:"join_mode" bson:"join_mode"`
	MessagePermission int    `json:"message_permission" bson:"message_permission"`
	RoomOwnerID       string `json:"room_owner_id,omitempty" bson:"room_owner_id"`
	UserRole          int    `json:"user_role" bson:"-"`
	InviteLink        string `json:"invite_link" bson:"invite_link" binding:"omitempty"`
}

type ActivitiesResponse struct {
	Items      []ActivityItem `json:"items"`
	HasNext    bool           `json:"has_next"`
	NextCursor string         `json:"next_cursor,omitempty"`
}
