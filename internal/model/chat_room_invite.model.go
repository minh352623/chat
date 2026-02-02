package model

import "time"

// InviteStatus constants
const (
	InviteStatusActive   = 0 // Active invite
	InviteStatusDisabled = 1 // Disabled invite
)

type ChatRoomInvite struct {
	ID         string     `json:"id" bson:"_id"`
	RoomID     string     `json:"room_id" bson:"room_id"`
	InviteCode string     `json:"invite_code" bson:"invite_code"` // Unique code for deep link
	CreatedBy  string     `json:"created_by" bson:"created_by"`
	MaxUses    int        `json:"max_uses" bson:"max_uses"` // 0 = unlimited
	UsedCount  int        `json:"used_count" bson:"used_count"`
	ExpiresAt  *time.Time `json:"expires_at" bson:"expires_at"` // nil = never expire
	Status     int        `json:"status" bson:"status"`         // 0=Active, 1=Disabled
	CreatedAt  time.Time  `json:"created_at" bson:"created_at"`
}
