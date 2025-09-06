package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
	PostStatusArchived  PostStatus = "archived"
)

type Post struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Title          string        `json:"title" bson:"title"`
	Type           string        `json:"type" bson:"type"`
	Description    string        `json:"description" bson:"description" binding:"required"`
	OwnerID        string        `bson:"owner_id" json:"owner_id"`
	Content        string        `bson:"content" json:"content"`
	Media          []Media       `bson:"media,omitempty" json:"media,omitempty"`
	Likes          int           `bson:"likes" json:"likes"`
	Tags           []string      `json:"tags" bson:"tags"`
	Status         PostStatus    `bson:"status" json:"status"`
	Participants   []string      `json:"participants" bson:"participants" binding:"required"`
	IsAllowComment bool          `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	CreatedAt      time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updated_at"`
}

type PostWithComments struct {
	Post
	Comments []CommentReply `json:"comments"`
}

type Media struct {
	Type string `bson:"type" json:"type"` // image, video, etc.
	URL  string `bson:"url" json:"url"`
}

type PostLike struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PostID    bson.ObjectID `bson:"post_id" json:"post_id"`
	UserID    string        `bson:"user_id" json:"user_id"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

type CreatePostRequest struct {
	Content string   `json:"content" binding:"required"`
	Media   []string `json:"media,omitempty"`
}

type UpdatePostRequest struct {
	Content string     `json:"content,omitempty"`
	Media   []Media    `json:"media,omitempty"`
	Status  PostStatus `json:"status,omitempty"`
}

type PostResponse struct {
	ID             string     `json:"id"`
	Title          string     `json:"title" bson:"title"`
	Type           string     `json:"type" bson:"type"`
	Description    string     `json:"description" bson:"description" binding:"required"`
	OwnerID        string     `bson:"owner_id" json:"owner_id"`
	Content        string     `bson:"content" json:"content"`
	Media          []Media    `bson:"media,omitempty" json:"media,omitempty"`
	Likes          int        `bson:"likes" json:"likes"`
	Tags           []string   `json:"tags" bson:"tags"`
	Status         PostStatus `bson:"status" json:"status"`
	Liked          bool       `json:"liked"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Participants   []string   `json:"participants" bson:"participants" binding:"required"`
	IsAllowComment bool       `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	TotalCount int64          `json:"total_count"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
}
