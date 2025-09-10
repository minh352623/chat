package model

import "time"

type Channel struct {
	ID          string    `json:"id" bson:"_id" binding:"omitempty"`
	ChannelSlug string    `json:"channel_slug" bson:"channel_slug" binding:"required"`
	Logo        string    `json:"logo" bson:"logo" binding:"omitempty"`
	Name        string    `json:"name" bson:"name" binding:"required"`
	IsOnline    bool      `json:"is_online" bson:"is_online" binding:"omitempty"`
	Description string    `json:"description" bson:"description" binding:"omitempty"`
	Active      bool      `json:"active" bson:"active" binding:"omitempty"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}
