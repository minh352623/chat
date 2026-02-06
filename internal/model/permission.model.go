package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Permission represents a granular permission in the system
type Permission struct {
	ID          bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Slug        string        `json:"slug" bson:"slug" binding:"required"` // e.g., "reels.approve"
	Name        string        `json:"name" bson:"name" binding:"required"`
	Description string        `json:"description" bson:"description"`
	Module      string        `json:"module" bson:"module"` // Grouping, e.g., "reels", "users"
	CreatedAt   time.Time     `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" bson:"updated_at"`
}

type CreatePermissionRequest struct {
	Slug        string `json:"slug" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Module      string `json:"module"`
}

type UpdatePermissionRequest struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Module      string `json:"module"`
}

type CursorParams struct {
	Cursor *string `json:"cursor" form:"cursor"`
	Limit  *int    `json:"limit" form:"limit"`
}

type PermissionCursorResponse struct {
	Permissions []Permission `json:"permissions"`
	Total       int64        `json:"total"`
	HasNext     bool         `json:"has_next"`
	NextCursor  string       `json:"next_cursor"`
	Limit       int          `json:"limit"`
}
