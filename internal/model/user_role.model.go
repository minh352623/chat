package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// UserRole represents the mapping between a user and a role
type UserRole struct {
	ID        bson.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    string        `json:"user_id" bson:"user_id" binding:"required"`
	RoleID    string        `json:"role_id" bson:"role_id" binding:"required"` // Reference to Role ID
	CreatedAt time.Time     `json:"created_at" bson:"created_at"`
}
