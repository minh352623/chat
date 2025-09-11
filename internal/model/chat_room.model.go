package model

import "time"

type ChatRoom struct {
	ID           string    `json:"id" bson:"_id" binding:"omitempty"`
	Name         string    `json:"name" bson:"name" binding:"required"`
	Logo         string    `json:"logo" bson:"logo" binding:"omitempty"`
	Participants []string  `json:"participants" bson:"participants" binding:"required"`
	CreatedAt    time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}

type ChatRoomResponse struct {
	ChatRoom
	MessageNewCount *int `json:"message_new_count" binding:"omitempty"`
}
