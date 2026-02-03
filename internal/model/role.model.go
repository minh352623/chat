package model

import "time"

// Role represents a role that contains a set of permissions
type Role struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Name        string    `json:"name" bson:"name" binding:"required"`
	Slug        string    `json:"slug" bson:"slug" binding:"required"` // e.g., "super_admin"
	Description string    `json:"description" bson:"description"`
	Permissions []string  `json:"permissions" bson:"permissions"` // List of Permission Slugs
	IsSystem    bool      `json:"is_system" bson:"is_system"`     // System roles cannot be deleted
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required"`
	Slug        string   `json:"slug" binding:"required"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type UpdateRoleRequest struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type RoleCursorResponse struct {
	Roles      []Role `json:"roles"`
	Total      int64  `json:"total"`
	HasNext    bool   `json:"has_next"`
	NextCursor string `json:"next_cursor"`
	Limit      int    `json:"limit"`
}
