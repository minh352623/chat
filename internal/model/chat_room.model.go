package model

import "time"

type ChatRoom struct {
	ID           string    `json:"id" bson:"_id" binding:"omitempty"`
	Name         string    `json:"name" bson:"name" binding:"required"`
	Participants []string  `json:"participants" bson:"participants" binding:"required"`
	CreatedAt    time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}
