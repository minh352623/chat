package model

import (
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ReelApprovingStatus string

const (
	ReelApprovingStatusPending  ReelApprovingStatus = "pending"
	ReelApprovingStatusApproved ReelApprovingStatus = "approved"
	ReelApprovingStatusRejected ReelApprovingStatus = "rejected"
)

type ReelStatus string

const (
	ReelStatusPublished ReelStatus = "published"
	ReelStatusDraft     ReelStatus = "draft"
	ReelStatusPrivate   ReelStatus = "private"
	ReelStatusDeleted   ReelStatus = "deleted"
	ReelStatusArchived  ReelStatus = "archived"
)

type ReelTypes string

const (
	ReelAlertType   ReelTypes = "alert"
	ReelWarningType ReelTypes = "warning"
	ReelDangerType  ReelTypes = "danger"
)

type ReelSort string

const (
	ReelSortedASC  ReelSort = "asc"
	ReelSortedDESC ReelSort = "desc"
)

type ApprovedReelStatusArgs struct {
	ReelID          string              `json:"reel_id" binding:"required"`
	Reason          *string             `json:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" binding:"required"`
}

type ApprovedReelsBaseInfo struct {
	Reason          *string             `json:"reason" bson:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" bson:"approving_status" binding:"required"`
	ApprovedBy      string              `json:"approved_by" bson:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" bson:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" bson:"updated_at" binding:"required"`
	ReelID          bson.ObjectID       `json:"reel_id" bson:"reel_id" binding:"required"`
}

type ApprovedReelBaseResponse struct {
	Reason          *string             `json:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" binding:"required"`
	ApprovedBy      uuid.UUID           `json:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" binding:"required"`
}

type UpdateReelArgs struct {
	Content        *string  `json:"content,omitempty"`
	Media          []string `json:"media,omitempty"`
	Thumbnail      *string  `json:"thumbnail,omitempty"`
	Title          *string  `json:"title" bson:"title"`
	Info           *string  `json:"info" bson:"info"`
	Sound          string   `json:"sound,omitempty"`
	Value          *string  `json:"value" bson:"value"`
	Tags           []string `json:"tags" bson:"tags"`
	Description    *string  `json:"description" bson:"description"`
	IsAllowComment *bool    `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type CreateReelArgs struct {
	Content      string     `json:"content" binding:"required"`
	Media        []string   `json:"media,omitempty"`
	Thumbnail    string     `json:"thumbnail,omitempty"`
	Sound        string     `json:"sound,omitempty"`
	Title        string     `json:"title" bson:"title" binding:"required"`
	Info         string     `json:"info" bson:"info"`
	Value        string     `json:"value" bson:"value"`
	Description  string     `json:"description" bson:"description"`
	Tags         []string   `json:"tags" bson:"tags"`
	Status       ReelStatus `bson:"status" json:"status" binding:"oneof=published draft private archived"`
	Participants []string   `json:"participants" bson:"participants"`
	//Conditions     ConditionDto `json:"conditions" bson:"conditions"`
	ScheduledAt    *time.Time `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	IsAllowComment bool       `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type ReelResponse struct {
	ReelBaseInfo
	Owner               *AuthorBaseInfoDto `bson:"owner" json:"owner"`
	Likes               int                `bson:"likes" json:"likes"`
	TotalUnreadComments int64              `bson:"total_unread_comments" json:"total_unread_comments" binding:"omitempty"`
	TotalComments       int                `json:"total_comments"`
	OldestUnreadComment *string            `json:"oldest_unread_comment" bson:"oldest_unread_comment" binding:"omitempty"`
	Liked               bool               `json:"liked"`
}

type ReelCursorParams struct {
	Cursor *string   `form:"cursor" json:"cursor,omitempty"`
	Limit  *int      `form:"limit" json:"limit,omitempty"`
	Sort   *string   `form:"sort" json:"sort,omitempty"`
	Sorted *ReelSort `form:"sorted" json:"sorted,omitempty"`
}

type ReelCursorResponse struct {
	Reels      []ReelResponse `json:"reels"`
	Total      int            `json:"total"`
	HasMore    bool           `json:"has_more"`
	NextCursor string         `json:"next_cursor"`
}

type ReelBaseInfo struct {
	ID                 bson.ObjectID          `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Title              string                 `json:"title" bson:"title"`
	Type               PostTypes              `json:"type" bson:"type"`
	Info               string                 `json:"info" bson:"info"`
	Value              string                 `json:"value" bson:"value"`
	Description        string                 `json:"description" bson:"description"`
	OwnerID            string                 `bson:"owner_id" json:"owner_id"`
	Content            string                 `bson:"content" json:"content"`
	Media              []Media                `bson:"media,omitempty" json:"media,omitempty"`
	Thumbnail          Media                  `bson:"thumbnail,omitempty" json:"thumbnail,omitempty"`
	Sound              string                 `json:"sound,omitempty"`
	Tags               []string               `json:"tags" bson:"tags"`
	Status             ReelStatus             `bson:"status" json:"status"`
	ApprovingStatus    ReelApprovingStatus    `bson:"approving_status" json:"approving_status"`
	Participants       []string               `json:"participants" bson:"participants"`
	IsAllowComment     bool                   `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	CreatedAt          time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time              `bson:"updated_at" json:"updated_at"`
	UpdatedBy          *string                `bson:"updated_by" json:"updated_by"`
	ScheduledAt        *time.Time             `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	NotificationStatus NotificationSentStatus `json:"notification_status" bson:"notification_status"`
}
