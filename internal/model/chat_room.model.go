package model

import (
	"time"
)

// RoomType constants
const (
	RoomTypeDirect = 0 // 1-1 chat
	RoomTypeGroup  = 1 // Group chat
)

// JoinMode constants
const (
	JoinModeAuto     = 0 // Auto join when clicking invite link
	JoinModeApproval = 1 // Require owner approval to join
)

// RoomStatus constants
const (
	RoomStatusActive   = 0
	RoomStatusArchived = 1
)

// MessagePermission constants
const (
	MessagePermissionAll       = 0 // All members can send messages
	MessagePermissionOwnerOnly = 1 // Only owner can send messages
)

type ChatRoom struct {
	ID                string    `json:"id" bson:"_id" binding:"omitempty"`
	Name              string    `json:"name" bson:"name" binding:"required"`
	Logo              string    `json:"logo" bson:"logo" binding:"omitempty"`
	ApiKey            string    `json:"api_key" bson:"api_key" binding:"omitempty"`
	OwnerID           string    `json:"owner_id" bson:"owner_id" binding:"omitempty"`
	RoomType          int       `json:"room_type" bson:"room_type" binding:"omitempty"`
	JoinMode          int       `json:"join_mode" bson:"join_mode" binding:"omitempty"`
	MessagePermission int       `json:"message_permission" bson:"message_permission" binding:"omitempty"`
	Participants      []string  `json:"participants" bson:"participants" binding:"required"`
	Status            int       `json:"status" bson:"status" binding:"omitempty"`
	InviteLink        string    `json:"invite_link" bson:"invite_link" binding:"omitempty"`
	CreatedAt         time.Time `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt         time.Time `json:"updated_at" bson:"updated_at" binding:"omitempty"`
}
