package model

import (
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type MarkNotificationsReadRequest struct {
	NotificationIDs []string `json:"notification_ids" binding:"required,min=1,dive,required"`
}

type ListCommentsByPostIDWithCursorRequest struct {
	FromCommentID *string `json:"from_comment_id" bson:"from_comment_id,omitempty"`
	NumberOfStart *int    `json:"number_of_start" bson:"number_of_start,omitempty"`
	NumberOfEnd   *int    `json:"number_of_end" bson:"number_of_end,omitempty"`
}

// Comment represents a comment on a post
type Comment struct {
	ID               bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	PostID           bson.ObjectID  `bson:"post_id" json:"post_id"`
	CommenterID      string         `bson:"commenter_id" json:"commenter_id"`
	Content          string         `bson:"content" json:"content"`
	ReelID           *int           `bson:"reel_id" json:"reel_id"`
	Likes            int            `bson:"likes" json:"likes"`
	ParentCommentID  *bson.ObjectID `bson:"parent_comment_id,omitempty" json:"parent_comment_id,omitempty"`
	ReplyToCommentID *bson.ObjectID `bson:"reply_to_comment_id,omitempty" json:"reply_to_comment_id,omitempty"`
	TimePin          *time.Time     `json:"time_pin,omitempty" bson:"time_pin,omitempty"`
	CreatedAt        time.Time      `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time      `bson:"updated_at" json:"updated_at"`
}

// CommentLike represents a like on a comment (also used for replies)
type CommentLike struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	CommentID bson.ObjectID `bson:"comment_id" json:"comment_id"`
	UserID    string        `bson:"user_id" json:"user_id"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

// CreateCommentRequest represents the request to create a new comment or reply
type CreateCommentRequest struct {
	PostID           string `json:"post_id" binding:"omitempty"`
	ParentCommentID  string `json:"parent_comment_id" binding:"omitempty"`
	ReplyToCommentID string `json:"reply_to_comment_id" binding:"omitempty"`
	Content          string `json:"content" binding:"required"`
}

// UpdateCommentRequest represents the request to update an existing comment
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type ReplyToComment struct {
	ID               bson.ObjectID     `bson:"_id,omitempty" json:"id"`
	PostID           bson.ObjectID     `bson:"post_id" json:"post_id"`
	CommenterID      string            `bson:"commenter_id" json:"commenter_id"`
	Content          string            `bson:"content" json:"content"`
	Likes            int               `bson:"likes" json:"likes"`
	ParentCommentID  *bson.ObjectID    `bson:"parent_comment_id,omitempty" json:"parent_comment_id,omitempty"`
	ReplyToCommentID *bson.ObjectID    `bson:"reply_to_comment_id,omitempty" json:"reply_to_comment_id,omitempty"`
	TimePin          *time.Time        `json:"time_pin,omitempty" bson:"time_pin,omitempty"`
	CreatedAt        time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time         `bson:"updated_at" json:"updated_at"`
	Commenter        AuthorBaseInfoDto `json:"commenter"`
}

type RepliedComment struct {
	ID               bson.ObjectID     `json:"id" bson:"_id"`
	PostID           bson.ObjectID     `json:"post_id" bson:"post_id"`
	CommenterID      string            `json:"commenter_id" bson:"commenter_id"`
	Commenter        AuthorBaseInfoDto `json:"commenter"`
	Content          string            `json:"content"`
	Likes            int               `json:"likes"`
	Replies          int64             `json:"replies"`
	ParentCommentID  *bson.ObjectID    `json:"parent_comment_id,omitempty" bson:"parent_comment_id,omitempty" binding:"omitempty"`
	ReplyToCommentID *bson.ObjectID    `json:"reply_to_comment_id" bson:"reply_to_comment_id" binding:"omitempty"`
	ReplyToComment   ReplyToComment    `json:"reply_to_comment"`
	TimePin          *time.Time        `json:"time_pin,omitempty" bson:"time_pin,omitempty"`
	CreatedAt        time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at" bson:"updated_at"`
	Liked            bool              `json:"liked"`                                                  // Whether the requesting user has liked this comment
	CommentLeft      int               `bson:"comment_left" json:"comment_left" binding:"omitempty"`   // For tree nodes
	CommentRight     int               `bson:"comment_right" json:"comment_right" binding:"omitempty"` // For tree nodes
}

// CommentReply represents the response for a comment or reply
type CommentReply struct {
	ID               bson.ObjectID     `json:"id" bson:"_id"`
	PostID           bson.ObjectID     `json:"post_id" bson:"post_id"`
	CommenterID      string            `json:"commenter_id" bson:"commenter_id"`
	Commenter        AuthorBaseInfoDto `json:"commenter"`
	Content          string            `json:"content"`
	Likes            int               `json:"likes"`
	Replies          int64             `json:"replies"`
	IsRead           *bool             `json:"is_read"`
	ParentCommentID  *bson.ObjectID    `json:"parent_comment_id,omitempty" bson:"parent_comment_id,omitempty" binding:"omitempty"`
	ReplyToCommentID *bson.ObjectID    `json:"reply_to_comment_id,omitempty" bson:"reply_to_comment_id,omitempty" binding:"omitempty"`
	ReplyToComment   *ReplyToComment   `json:"reply_to_comment" binding:"omitempty"`
	RepliedComments  []RepliedComment  `json:"replied_comments,omitempty"`
	TimePin          *time.Time        `json:"time_pin,omitempty" bson:"time_pin,omitempty"`
	CreatedAt        time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at" bson:"updated_at"`
	Liked            bool              `json:"liked"` // Whether the requesting user has liked this comment
}

// CommentListResponse represents a paginated list of comments
type CommentListResponse struct {
	Comments   []CommentReply `json:"comments"`
	TotalCount int64          `json:"total_count"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
}

type AuthorBaseInfoDto struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Avatar    string    `json:"avatar"`
}

// CommentCursorResponse represents cursor-based paginated list of comments
type CommentCursorResponse struct {
	Comments      []CommentReply `json:"comments"`
	TotalCount    int64          `json:"total_count"`
	TotalComments *int64         `json:"total_comments"`
	HasNext       bool           `json:"has_next"`
	NextCursor    string         `json:"next_cursor,omitempty"`
}
