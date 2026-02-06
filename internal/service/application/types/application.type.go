package types

import (
	"ecom/internal/model"
	"time"
)

type ApplicationDto struct {
	ID            int        `json:"id"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Url           string     `json:"url"`
	ApiKey        string     `json:"api_key"`
	IsGetAllReels bool       `json:"is_get_all_reels"`
	SortReels     string     `json:"sort_reels"`
	BasicAuth     string     `json:"basic_auth"`
	TargetUrl     string     `json:"target_url"`
	DateCreated   time.Time  `json:"date_created"`
	DateUpdated   *time.Time `json:"date_updated"`
	MaxFileSize   int        `json:"max_file_size"`
	DefaultMedia  *string    `json:"default_media" binding:"omitempty"`
}

type GetAcademicYearWithPaginationParams struct {
	model.PaginationRequest
	Q string `form:"q"`
}

type PaginationMeta struct {
	CurrentPage int  `json:"current_page"`
	PageSize    int  `json:"page_size"`
	TotalItems  int  `json:"total_items"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrev     bool `json:"has_prev"`
}

type PaginatedApplicationsResponse struct {
	Applications []ApplicationDto `json:"applications"`
	Pagination   PaginationMeta   `json:"pagination"`
}

type StatusDto struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Status   string `json:"status"`
	Position int    `json:"position"`
}

type GetStatusParams struct {
	model.PaginationRequest
	Q string `form:"q"`
}
