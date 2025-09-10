package types

import (
	"ecom/internal/model"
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
	Body         any       `json:"body"`
	Locale       string    `json:"locale"`
	Status       string    `json:"status"`
	SubscriberId uuid.UUID `json:"subscriberId"`
	Title        string    `json:"title"`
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

type CreateNotificationDto struct {
	Title       string               `json:"title" binding:"required"`
	PostID      bson.ObjectID        `json:"post_id" bson:"post_id"`
	CommentID   bson.ObjectID        `json:"comment_id" bson:"comment_id"`
	Type        NotificationType     `json:"type"`
	Category    NotificationCategory `json:"category"`
	Message     string               `json:"message" binding:"required"`
	Data        any                  `json:"data"`
	ScheduledAt *time.Time           `json:"scheduledAt"`
	SenderID    string               `json:"sender_id"`
	Recipient   string               `json:"recipient" binding:"required"`
}

type MessageDataDto struct {
	Sender  model.CommenterBaseInfoDto `json:"sender"`
	Message string                     `json:"message"`
}

type CreateUserNotificationDto struct {
	ID             bson.ObjectID          `bson:"_id" json:"id"`
	UserID         string                 `json:"user_id" binding:"required" bson:"user_id"`
	NotificationID bson.ObjectID          `bson:"notification_id" json:"notification_id"`
	IsRead         bool                   `json:"is_read" bson:"is_read"`
	ReadAt         time.Time              `json:"read_at" bson:"read_at"`
	Status         UserNotificationStatus `json:"status" bson:"status"`
	CreatedAt      time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time              `bson:"updated_at" json:"updated_at"`
}

type SendNotificationDto struct {
	ChannelName string                  `json:"channelName" binding:"required"`
	EventName   string                  `json:"eventName" binding:"required"`
	Title       string                  `json:"title" binding:"required"`
	Message     SendNotificationMessage `json:"message" binding:"required"`
}

type SendNotificationMessage struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
}

type SendNovuNotificationDto struct {
	SendNotificationMessage
	Type string `json:"type"`
}

