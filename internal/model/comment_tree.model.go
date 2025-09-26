package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CommentTree struct {
	ID              bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	PostID          bson.ObjectID  `bson:"post_id" json:"post_id"`
	CommenterID     string         `bson:"commenter_id" json:"commenter_id"`
	Content         string         `bson:"content" json:"content"`
	Likes           int            `bson:"likes" json:"likes"`
	ParentCommentID *bson.ObjectID `bson:"parent_comment_id,omitempty" json:"parent_comment_id,omitempty"`
	CommentLeft     int            `bson:"comment_left" json:"comment_left"`
	CommentRight    int            `bson:"comment_right" json:"comment_right"`
	TimePin         *time.Time     `json:"time_pin,omitempty" bson:"time_pin,omitempty"`
	CreatedAt       time.Time      `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time      `bson:"updated_at" json:"updated_at"`
}

type CreateCommentTreeRequest struct {
	PostID          bson.ObjectID  `bson:"post_id" json:"post_id"`
	CommenterID     string         `bson:"commenter_id" json:"commenter_id"`
	Content         string         `bson:"content" json:"content"`
	ParentCommentID *bson.ObjectID `bson:"parent_comment_id,omitempty" json:"parent_comment_id,omitempty"`
}
