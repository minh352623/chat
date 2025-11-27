package types

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type NotificationCategory string

const (
	NotificationCategoryPostComment  NotificationCategory = "post_comment"
	NotificationCategoryPostLike     NotificationCategory = "post_like"
	NotificationCategoryCommentReply NotificationCategory = "comment_reply"
	NotificationCategoryCommentLike  NotificationCategory = "comment_like"
)

type NotificationType string

const (
	NotificationTypeAlert   NotificationType = "alert"
	NotificationTypeWarning NotificationType = "warning"
	NotificationTypeDanger  NotificationType = "danger"
)

type NotificationData struct {
	ChannelName string                  `json:"channelName" binding:"required"`
	EventName   string                  `json:"eventName" binding:"required"`
	Title       string                  `json:"title" binding:"required"`
	Message     SendNotificationMessage `json:"message" binding:"required"`
}

type SendNotificationMessage struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
}

type PresenceData struct {
	Client string `json:"client"`
	User   string `json:"user"`
}

type UsersOnlineRes struct {
	Users []string `json:"users"`
}

type UserNotificationStatus string

const (
	UserNotificationStatusProcessing UserNotificationStatus = "processing"
	UserNotificationStatusSent       UserNotificationStatus = "sent"
	UserNotificationStatusFailed     UserNotificationStatus = "failed"
)

type NotificationDto struct {
	ID          bson.ObjectID        `json:"id" bson:"_id"`
	Title       string               `json:"title" binding:"required"`
	PostID      bson.ObjectID        `json:"post_id" bson:"post_id"`
	CommentID   bson.ObjectID        `json:"comment_id" bson:"comment_id"`
	Type        NotificationType     `json:"type"`
	Category    NotificationCategory `json:"category"`
	Message     string               `json:"message" binding:"required"`
	ScheduledAt *time.Time           `json:"scheduledAt"`
	CreatedAt   time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time            `bson:"updated_at" json:"updated_at"`
}

type SendNovuNotificationDto struct {
	SendNotificationMessage
	Type string `json:"type"`
}

type ApiResponse struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	TimeStamp time.Time       `json:"timestamp"`
	Path      string          `json:"path"`
}

type FcmSendNotificationToUserDevicesDto struct {
	SubscriberIDs []uuid.UUID `json:"subscriberIds"`
	Title         string      `json:"title"`
	Body          string      `json:"body"`
}
