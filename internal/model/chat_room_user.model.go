package model

import "time"

// Role constants
const (
	RoleMember = 0 // Regular member
	RoleAdmin  = 1 // Admin
	RoleOwner  = 2 // Owner/Creator
)

// Status constants
const (
	StatusPending = 0 // Waiting for approval
	StatusActive  = 1 // Active member
	StatusLeft    = 2 // Left the room
	StatusKicked  = 3 // Kicked from room
)

type ChatRoomUser struct {
	ID              string    `json:"id" bson:"_id"`
	ChatRoomID      string    `json:"chat_room_id" bson:"chat_room_id"`
	UserID          string    `json:"user_id" bson:"user_id"`
	ApiKey          string    `json:"api_key" bson:"api_key"`
	Role            int       `json:"role" bson:"role"`
	Status          int       `json:"status" bson:"status"`
	MessageNewCount int       `json:"message_new_count" bson:"message_new_count"`
	JoinedAt        time.Time `json:"joined_at" bson:"joined_at"`
	CreatedAt       time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" bson:"updated_at"`
}
