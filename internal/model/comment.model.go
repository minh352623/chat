package model

import "time"

type Comment struct {
	ID          string    `json:"id" bson:"_id" binding:"omitempty"`
	Content     string    `json:"content" bson:"content" binding:"required"`
	PostID      string    `json:"post_id" bson:"post_id" binding:"required"`
	CommenterID string    `json:"commenter_id" bson:"commenter_id" binding:"required"`
	TimePin     time.Time `json:"time_pin" bson:"time_pin" binding:"omitempty"`
	Likes       int       `json:"likes" bson:"likes" binding:"omitempty"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}

type CommentReply struct {
	ID              string    `json:"id" bson:"_id" binding:"omitempty"`
	Content         string    `json:"content" bson:"content" binding:"required"`
	ParentCommentID string    `json:"parent_comment_id" bson:"parent_comment_id" binding:"omitempty"`
	CommenterID     string    `json:"commenter_id" bson:"commenter_id" binding:"required"`
	CreatedAt       time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt       time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}
