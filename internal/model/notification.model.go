package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type NotificationStatus string

const (
	NotificationStatusUnread NotificationStatus = "unread"
	NotificationStatusRead   NotificationStatus = "read"
)

type NotificationSentStatus string

const (
	NotificationSendStatusUnsent  NotificationSentStatus = "unsent"
	NotificationSendStatusSent    NotificationSentStatus = "sent"
	NotificationSendStatusDeleted NotificationSentStatus = "deleted"
)

type Notification struct {
	ID          bson.ObjectID          `bson:"_id,omitempty" json:"id"`
	PostID      bson.ObjectID          `bson:"post_id" json:"post_id"`
	Title       string                 `bson:"title" json:"title"`
	Content     string                 `bson:"content" json:"content"`
	Type        string                 `bson:"type" json:"type"`
	Status      NotificationSentStatus `bson:"status" json:"status"`
	CreatedBy   string                 `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time              `bson:"updated_at" json:"updated_at"`
	ScheduledAt *time.Time             `bson:"scheduled_at" json:"scheduled_at"`
}

type UserNotification struct {
	ID             bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	NotificationID bson.ObjectID      `bson:"notification_id" json:"notification_id"`
	UserID         string             `bson:"user_id" json:"user_id"`
	Status         NotificationStatus `bson:"status" json:"status"`
	ReadAt         *time.Time         `bson:"read_at,omitempty" json:"read_at,omitempty"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

type ReelApproveNotification struct {
	UserID                    string             `bson:"user_id" json:"user_id"`
	Status                    NotificationStatus `bson:"status" json:"status"`
	ReadAt                    *time.Time         `bson:"read_at,omitempty" json:"read_at,omitempty"`
	CreatedAt                 time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt                 time.Time          `bson:"updated_at" json:"updated_at"`
	ID                        bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	ReelID                    string             `bson:"reel_id" json:"reel_id"`
	NotificationID            string             `bson:"notification_id" json:"notification_id"`
	PeerTubeReceivedAccountID int                `bson:"peertube_receiver_account_id" json:"peertube_receiver_account_id"`
	PeerTubeSenderAccountID   int                `bson:"peertube_sender_account_id" json:"peertube_sender_account_id"`
}

type ReelNotification struct {
	UserID                    string             `bson:"user_id" json:"user_id"`
	Status                    NotificationStatus `bson:"status" json:"status"`
	ReadAt                    *time.Time         `bson:"read_at,omitempty" json:"read_at,omitempty"`
	CreatedAt                 time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt                 time.Time          `bson:"updated_at" json:"updated_at"`
	ID                        bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	ReelID                    string             `bson:"reel_id" json:"reel_id"`
	NotificationID            int                `bson:"notification_id" json:"notification_id"`
	PeerTubeReceivedAccountID int                `bson:"peertube_receiver_account_id" json:"peertube_receiver_account_id"`
	PeerTubeSenderAccountID   int                `bson:"peertube_sender_account_id" json:"peertube_sender_account_id"`
}

type NotificationResponse struct {
	ID             string     `json:"id"`
	PostID         string     `json:"post_id"`
	NotificationID string     `json:"notification_id"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	Type           string     `json:"type"`
	CreatedBy      string     `json:"created_by"`
	Status         string     `json:"status"`
	ReadAt         *time.Time `json:"read_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type NotificationListResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	TotalCount    int64                  `json:"total_count"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

type MarkNotificationReadRequest struct {
	NotificationID string `json:"notification_id" binding:"required"`
}
