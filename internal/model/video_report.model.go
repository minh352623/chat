package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ReportReason represents a predefined reason for reporting a video
type ReportReason struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string        `bson:"title" json:"title" binding:"required"`
	Description string        `bson:"description" json:"description"`
	IsActive    bool          `bson:"is_active" json:"is_active"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}

// ReporterInfo represents the reporter's information
type ReporterInfo struct {
	UserID   string `bson:"user_id" json:"user_id"`
	Email    string `bson:"email" json:"email"`
	Name     string `bson:"name" json:"name"`
	Username string `bson:"username" json:"username"`
}

// VideoReport represents a report made by a user against a video
type VideoReport struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	VideoID      string        `bson:"video_id" json:"video_id" binding:"required"`
	ReasonID     string        `bson:"reason_id" json:"reason_id" binding:"required"`
	UserReporter string        `bson:"user_reporter" json:"user_reporter" binding:"required"`
	ReporterInfo *ReporterInfo `bson:"reporter_info,omitempty" json:"reporter_info,omitempty"`
	Description  string        `bson:"description" json:"description"`
	Status       ReportStatus  `bson:"status" json:"status"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

// ReportStatus represents the status of a video report
type ReportStatus string

const (
	ReportStatusPending  ReportStatus = "pending"
	ReportStatusReviewed ReportStatus = "reviewed"
	ReportStatusResolved ReportStatus = "resolved"
	ReportStatusRejected ReportStatus = "rejected"
)

// CreateReportReasonArgs represents the arguments for creating a report reason
type CreateReportReasonArgs struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

// UpdateReportReasonArgs represents the arguments for updating a report reason
type UpdateReportReasonArgs struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

// CreateVideoReportArgs represents the arguments for creating a video report
type CreateVideoReportArgs struct {
	VideoID     string `json:"video_id" binding:"required"`
	ReasonID    string `json:"reason_id" binding:"required"`
	Description string `json:"description"`
}

// CreateVideoReportWithReasonsArgs represents the arguments for creating video reports with multiple reasons
type CreateVideoReportWithReasonsArgs struct {
	VideoID     string   `json:"video_id" binding:"required"`
	ReasonIDs   []string `json:"reason_ids" binding:"required,min=1"`
	Description string   `json:"description"`
}

// CreateVideoReportWithReasonsResponse represents the response for creating video reports with multiple reasons
type CreateVideoReportWithReasonsResponse struct {
	VideoID string                             `json:"video_id"`
	Reports []CreateVideoReportWithReasonsItem `json:"reports"`
	Success int                                `json:"success"`
	Failed  int                                `json:"failed"`
}

// CreateVideoReportWithReasonsItem represents each report result
type CreateVideoReportWithReasonsItem struct {
	ReasonID string `json:"reason_id"`
	ReportID string `json:"report_id,omitempty"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

// ReportedVideoGroupResponse represents a video with its report count
type ReportedVideoGroupResponse struct {
	VideoID      string        `json:"video_id" bson:"_id"`
	ReportCount  int64         `json:"report_count" bson:"report_count"`
	Reports      []VideoReport `json:"reports" bson:"reports"`
	VideoInfo    *ReelBaseInfo `json:"video_info,omitempty"`
	LatestReport time.Time     `json:"latest_report" bson:"latest_report"`
}

// ReportedVideosGroupPaginationParams represents the pagination params for reported videos (cursor-based)
type ReportedVideosGroupPaginationParams struct {
	Cursor *string       `form:"cursor" json:"cursor,omitempty"`
	Limit  *int          `form:"limit" json:"limit,omitempty"`
	Status *ReportStatus `form:"status" json:"status,omitempty"`
}

// ReportedVideosGroupCursorResponse represents the cursor-based paginated response for reported videos
type ReportedVideosGroupCursorResponse struct {
	Videos        []ReportedVideoGroupResponse `json:"videos"`
	Total         int64                        `json:"total"`
	NumberOfItems int                          `json:"number_of_items"`
	HasNext       bool                         `json:"has_next"`
	NextCursor    string                       `json:"next_cursor"`
}

// UpdateVideoHiddenStatusArgs represents the arguments for updating video hidden status
type UpdateVideoHiddenStatusArgs struct {
	VideoIDs []string `json:"video_ids" binding:"required,min=1"`
	IsHidden bool     `json:"is_hidden"`
}

// UpdateVideoHiddenStatusResponse represents the response for updating video hidden status
type UpdateVideoHiddenStatusResponse struct {
	VideoID  string `json:"video_id"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
	IsHidden bool   `json:"is_hidden"`
}

// ReportReasonCursorParams represents the cursor-based pagination params for report reasons
type ReportReasonCursorParams struct {
	Cursor   *string `form:"cursor" json:"cursor,omitempty"`
	Limit    *int    `form:"limit" json:"limit,omitempty"`
	IsActive *bool   `form:"is_active" json:"is_active,omitempty"`
}

// ReportReasonCursorResponse represents the cursor-based paginated response for report reasons
type ReportReasonCursorResponse struct {
	Reasons       []ReportReason `json:"reasons"`
	Total         int64          `json:"total"`
	NumberOfItems int            `json:"number_of_items"`
	HasNext       bool           `json:"has_next"`
	NextCursor    string         `json:"next_cursor"`
}

// VideoReportDetail represents detailed video report information
type VideoReportDetail struct {
	VideoReport
	Reason   *ReportReason      `json:"reason,omitempty"`
	Reporter *AuthorBaseInfoDto `json:"reporter,omitempty"`
}

type VideoReportDetailWithVideoInfo struct {
	Reports   []VideoReportDetail `json:"reports"`
	VideoInfo *ReelResponse       `json:"video_info,omitempty"`
}

// MarkReportsReviewedArgs represents the arguments for marking video reports as reviewed
type MarkReportsReviewedArgs struct {
	ReportIDs []string `json:"report_ids" binding:"required,min=1"`
}

// MarkReportsStatusArgs represents the arguments for updating video report statuses
type MarkReportsStatusArgs struct {
	ReportIDs []string     `json:"report_ids" binding:"required,min=1"`
	Status    ReportStatus `json:"status" binding:"required"`
}

// MarkReportsStatusResponse represents the response for updating video report statuses
type MarkReportsStatusResponse struct {
	ReportID string `json:"report_id"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
	Status   string `json:"status"`
}

// MarkReportsReviewedResponse represents the response for marking video reports as reviewed
type MarkReportsReviewedResponse struct {
	Results []MarkReportsStatusResponse `json:"results"`
	Success int                         `json:"success"`
	Failed  int                         `json:"failed"`
}
