package vo

import "time"

type GetLogsByActionReq struct {
	Action   string    `form:"action" binding:"required"`
	FromDate time.Time `form:"from_date" binding:"required"`
	ToDate   time.Time `form:"to_date" binding:"required"`
	Page     int       `form:"page" binding:"min=1"`
	Limit    int       `form:"limit" binding:"min=1,max=100"`
}

type GetLogsPaginatedReq struct {
	Actions         []string   `form:"actions,omitempty"`
	FromDate        *time.Time `form:"from_date,omitempty"`         // Filter by created_at
	ToDate          *time.Time `form:"to_date,omitempty"`           // Filter by created_at
	UpdatedFromDate *time.Time `form:"updated_from_date,omitempty"` // Filter by updated_at
	UpdatedToDate   *time.Time `form:"updated_to_date,omitempty"`   // Filter by updated_at
	Search          string     `form:"search,omitempty"`            // Search in after.title, after.description, after.items.title, after.items.description
	Page            *int       `form:"page" binding:"omitempty,min=1"`
	Limit           *int       `form:"limit" binding:"omitempty,min=1,max=100"`
	Platforms       []string   `form:"platforms,omitempty"`
}

type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	TotalPages  int   `json:"total_pages"`
	TotalItems  int64 `json:"total_items"`
}

type GetLogsPaginatedRes struct {
	Logs []interface{}  `json:"logs"`
	Meta PaginationMeta `json:"meta"`
}
