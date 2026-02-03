package model

import "time"

// UserRole represents the mapping between a user and a role
type UserRole struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	UserID    string    `json:"user_id" bson:"user_id" binding:"required"`
	RoleID    string    `json:"role_id" bson:"role_id" binding:"required"` // Reference to Role ID
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}
