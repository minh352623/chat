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
	Published ReelStatus = "published"
	Draft     ReelStatus = "draft"
	Private   ReelStatus = "private"
	Deleted   ReelStatus = "deleted"
	Archived  ReelStatus = "archived"
	Liked     ReelStatus = "liked"
	Disliked  ReelStatus = "disliked"
	Shared    ReelStatus = "shared"
	Approved  ReelStatus = "approved"
	Rejected  ReelStatus = "rejected"
	Pending   ReelStatus = "pending"
)

type ReelScheduleStatus string

const (
	ReelScheduleStatusPending   ReelScheduleStatus = "pending"
	ReelScheduleStatusPublished ReelScheduleStatus = "published"
	ReelScheduleStatusFailed    ReelScheduleStatus = "failed"
)

type ReelSchedule struct {
	ID          bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	ReelID      string             `bson:"reel_id" json:"reel_id"`
	ScheduledAt time.Time          `bson:"scheduled_at" json:"scheduled_at"`
	Status      ReelScheduleStatus `bson:"status" json:"status"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
	CreatedBy   string             `bson:"created_by" json:"created_by"`
}

type CreateReelScheduleArgs struct {
	ReelID      string    `json:"reel_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
}

type CreateReelScheduleItem struct {
	ReelID      string    `json:"reel_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
}

type CreateReelSchedulesBatchArgs struct {
	Schedules []CreateReelScheduleItem `json:"schedules" binding:"required,min=1,max=50"`
}

type CreateReelSchedulesBatchResponse struct {
	Successful   []ReelSchedule       `json:"successful"`
	Failed       []BatchScheduleError `json:"failed"`
	Total        int                  `json:"total"`
	SuccessCount int                  `json:"success_count"`
	FailureCount int                  `json:"failure_count"`
}

type BatchScheduleError struct {
	ReelID      string `json:"reel_id"`
	ScheduledAt string `json:"scheduled_at"`
	Error       string `json:"error"`
}

type UpdateReelScheduleArgs struct {
	ScheduledAt *time.Time          `json:"scheduled_at,omitempty"`
	Status      *ReelScheduleStatus `json:"status,omitempty"`
}

type ReelSchedulePaginationParams struct {
	Page     *int                `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize *int                `form:"pageSize" json:"pageSize" binding:"omitempty" default:"10"`
	Status   *ReelScheduleStatus `form:"status" json:"status,omitempty"`
	ReelID   *string             `form:"reel_id" json:"reel_id,omitempty"`
}

type ReelSchedulePaginationResponse struct {
	Schedules []ReelSchedule `json:"schedules"`
	Total     int64          `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"page_size"`
	TotalPage int            `json:"total_page"`
}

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

type ApproveReelArgs struct {
	ReelID string  `json:"reel_id" binding:"required"`
	Reason *string `json:"reason" binding:"omitempty"`
}

type RejectReelArgs struct {
	ReelID string  `json:"reel_id" binding:"required"`
	Reason *string `json:"reason" binding:"omitempty"`
}

type ApproveReelsArgs struct {
	ReelIDs []string `json:"reel_ids" binding:"required,min=1"`
	Reason  *string  `json:"reason" binding:"omitempty"`
}

type RejectReelsArgs struct {
	ReelIDs []string `json:"reel_ids" binding:"required,min=1"`
	Reason  *string  `json:"reason" binding:"omitempty"`
}

type UpdateReelsStatusArgs struct {
	ReelIDs []string   `json:"reel_ids" binding:"required,min=1"`
	Status  ReelStatus `json:"status" binding:"required,oneof=published draft private deleted archived liked disliked shared approved rejected pending"`
}

type StatsVideos struct {
	TotalLikes  int64 `json:"total_likes" bson:"total_likes"`
	TotalViews  int64 `json:"total_views" bson:"total_views"`
	TotalVideos int64 `json:"total_videos" bson:"total_videos"`
	TotalShares int64 `json:"total_shares" bson:"total_shares"`
}

type ApprovedReelsBaseInfo struct {
	Reason          *string             `json:"reason" bson:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" bson:"approving_status" binding:"required"`
	ApprovedBy      string              `json:"approved_by" bson:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" bson:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" bson:"updated_at" binding:"required"`
	ReelID          string              `json:"reel_id" bson:"reel_id" binding:"required"`
	ID              bson.ObjectID       `bson:"_id,omitempty" json:"id" binding:"omitempty"`
}

type ApprovedReelBaseResponse struct {
	ID              bson.ObjectID       `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Reason          *string             `json:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" binding:"required"`
	ApprovedBy      uuid.UUID           `json:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" binding:"required"`
}

type UpdateReelArgs struct {
	Content        *string    `json:"content,omitempty"`
	Media          []string   `json:"media,omitempty"`
	Thumbnail      FileUpload `json:"thumbnail,omitempty"`
	Title          *string    `json:"title" bson:"title"`
	Info           *string    `json:"info" bson:"info"`
	Sound          string     `json:"sound,omitempty"`
	Status         ReelStatus `json:"status,omitempty"`
	Value          *string    `json:"value" bson:"value"`
	Tags           []string   `json:"tags" bson:"tags" binding:"omitempty,min=1,max=5,min=2,max=30"`
	Description    *string    `json:"description" bson:"description"`
	IsAllowComment *bool      `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type FileUpload struct {
	StrBase64 string  `json:"str_base64" bson:"str_base64"`
	ByteFile  []byte  `json:"byte_file" bson:"byte_file"`
	Filename  *string `json:"filename" bson:"filename" binding:"omitempty"`
}

type CreateReelArgs struct {
	Content        string               `json:"content" binding:"omitempty"`
	Media          []FileUpload         `json:"media,omitempty"`
	Thumbnail      FileUpload           `json:"thumbnail,omitempty"`
	Sound          string               `json:"sound,omitempty"`
	Title          string               `json:"title" bson:"title" binding:"required"`
	Info           string               `json:"info" bson:"info"`
	Value          string               `json:"value" bson:"value"`
	Description    string               `json:"description" bson:"description"`
	Tags           []string             `json:"tags" bson:"tags" binding:"omitempty,min=1,max=4"`
	Status         ReelStatus           `bson:"status" json:"status" binding:"oneof=published draft private archived"`
	ApprovedStatus *ReelApprovingStatus `json:"approved_status" bson:"approved_status" binding:"omitempty"`
	Participants   []string             `json:"participants" bson:"participants"`
	//Conditions     ConditionDto `json:"conditions" bson:"conditions"`
	ScheduledAt    *time.Time `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	IsAllowComment bool       `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type ReelResponse struct {
	ReelBaseInfo
	Owner               *AuthorBaseInfoDto `bson:"owner" json:"owner"`
	Likes               int                `bson:"likes" json:"likes"`
	Dislikes            int                `bson:"dislikes" json:"dislikes"`
	Views               int                `bson:"views" json:"views"`
	TotalUnreadComments int64              `bson:"total_unread_comments" json:"total_unread_comments" binding:"omitempty"`
	TotalComments       int                `json:"total_comments"`
	OldestUnreadComment *int64             `json:"oldest_unread_comment" bson:"oldest_unread_comment" binding:"omitempty"`
	Liked               bool               `json:"liked"`
}

type ReelPaginationParams struct {
	Page            *int                `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize        *int                `form:"page_size" json:"page_size" binding:"omitempty" default:"10"`
	Tags            []string            `form:"tags" json:"tags" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `form:"approving_status" json:"approving_status,omitempty"`
	Status          ReelStatus          `form:"status" json:"status,omitempty"`
	Sort            *string             `form:"sort" json:"sort,omitempty"`
	Search          *string             `form:"search" json:"search,omitempty"`
	Sorted          *ReelSort           `form:"sorted" json:"sorted,omitempty"`
}

type ReelPaginationResponse struct {
	Reels     []ReelResponse `json:"reels"`
	Total     int            `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"page_size"`
	TotalPage int            `json:"total_page"`
}

type ReelCursorParams struct {
	Cursor          *string             `form:"cursor" json:"cursor,omitempty"`
	ApprovingStatus ReelApprovingStatus `form:"approving_status" json:"approving_status,omitempty"`
	Status          ReelStatus          `form:"status" json:"status,omitempty"`
	Limit           *int                `form:"limit" json:"limit,omitempty"`
	Sort            *string             `form:"sort" json:"sort,omitempty"`
	Search          *string             `form:"search" json:"search,omitempty"`
	Tags            []string            `form:"tags" json:"tags,omitempty"`
	Sorted          *ReelSort           `form:"sorted" json:"sorted,omitempty"`
}

type ReelCursorResponse struct {
	Reels         []ReelResponse `json:"reels"`
	Total         int            `json:"total"`
	NumberOfItems int            `json:"number_of_items"`
	HasNext       bool           `json:"has_next"`
	NextCursor    string         `json:"next_cursor"`
}

type ReelBaseInfo struct {
	ID                 string                 `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Title              string                 `json:"title" bson:"title"`
	Type               PostTypes              `json:"type" bson:"type"`
	Description        string                 `json:"description" bson:"description"`
	OwnerID            string                 `bson:"owner_id" json:"owner_id"`
	Content            string                 `bson:"content" json:"content" binding:"omitempty"`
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
	PeerTubeVideoUUID  *string                `bson:"peer_tube_video_uuid,omitempty" json:"peer_tube_video_uuid,omitempty"`
}

type ReelBaseStats struct {
	ReelID        string `bson:"_id,omitempty" json:"reel_id"`
	Likes         int    `bson:"likes" json:"likes"`
	Dislikes      int    `bson:"dislikes" json:"dislikes"`
	Views         int    `bson:"views" json:"views"`
	TotalComments int    `bson:"total_comments" json:"total_comments"`
}

type CreateReelComment struct {
	ReplyToCommentID *int   `json:"reply_to_comment_id" binding:"omitempty"`
	Content          string `json:"content" binding:"required"`
}

// CreateReelCommentRequest represents the request to create a new comment or reply
type CreateReelCommentRequest struct {
	ReelID           string `json:"reel_id" binding:"omitempty"`
	ReplyToCommentID *int   `json:"reply_to_comment_id" binding:"omitempty"`
	Content          string `json:"content" binding:"required"`
}

type ReelSimpleComment struct {
	ID               int                `json:"id" `
	ReelID           string             `json:"reel_id"`
	CommenterID      string             `json:"commenter_id" `
	Commenter        AuthorBaseInfoDto  `json:"commenter"`
	Content          string             `json:"content"`
	Replies          int64              `json:"replies"`
	IsOwner          *bool              `json:"is_owner"`
	IsRead           bool               `json:"is_read"`
	ParentCommentID  *int               `json:"parent_comment_id,omitempty" binding:"omitempty"`
	ReplyToCommentID *int               `json:"reply_to_comment_id,omitempty" binding:"omitempty"`
	ReplyToComment   *ReelSimpleComment `json:"reply_to_comment" binding:"omitempty"`
	CreatedAt        time.Time          `json:"created_at" `
	UpdatedAt        time.Time          `json:"updated_at" `
}

type ReelComment struct {
	ReelSimpleComment
	Replies []ReelSimpleComment `json:"replied_comments"`
}

type ReelCommentRepliesResponse struct {
	Replies      []ReelSimpleComment `json:"replied_comments"`
	TotalComment int                 `json:"total_comment"`
	TotalCount   int                 `json:"total_count"`
	HasNext      bool                `json:"has_next"`
	NextCursor   string              `json:"next_cursor"`
}

type ReelCommentResponse struct {
	Comments     []ReelComment `json:"comments"`
	TotalComment int           `json:"total_comment"`
	TotalCount   int           `json:"total_count"`
	HasNext      bool          `json:"has_next"`
	NextCursor   string        `json:"next_cursor"`
}

type MarkReelCommentNotificationsReadRequest struct {
	NotificationIDs []int `json:"notification_ids" binding:"required,min=1,dive,required"`
}

type MarkAllReelNotificationsReadRequest struct {
	ReelID string `json:"reel_id" binding:"required"`
}

type NotifyVideoViewRequest struct {
	CurrentTime int    `json:"current_time"`
	ViewEvent   string `json:"view_event"`
}

type CachedVideoSession struct {
	CurrentTime int64  `json:"currentTime"`
	SessionID   string `json:"sessionId"`
}
