package model

import "time"

type Post struct {
	ID             string    `json:"id" bson:"_id" binding:"omitempty"`
	Title          string    `json:"title" bson:"title" binding:"required"`
	Description    string    `json:"description" bson:"description" binding:"required"`
	Type           string    `json:"type" bson:"type" binding:"required"`
	Images         []string  `json:"images" bson:"images" binding:"required"`
	Likes          int       `json:"likes" bson:"likes" binding:"omitempty"`
	OwnerID        string    `json:"owner_id" bson:"owner_id" binding:"required"`
	Tags           []string  `json:"tags" bson:"tags" binding:"required"`
	Participants   []string  `json:"participants" bson:"participants" binding:"required"`
	IsAllowComment bool      `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty"`
	CreatedAt      time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt      time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}
