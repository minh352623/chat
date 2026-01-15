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
	DateCreated   time.Time  `json:"date_created"`
	DateUpdated   *time.Time `json:"date_updated"`
	MaxFileSize   int        `json:"max_file_size"`
}
type GetAcademicYearWithPaginationParams struct {
	model.PaginationRequest
	Q string `form:"q"`
}
