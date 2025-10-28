package types

import (
	"ecom/internal/model"
	"time"
)

type ApplicationDto struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Url         string     `json:"url"`
	ApiKey      string     `json:"api_key"`
	BasicAuth   string     `json:"basic_auth"`
	DateCreated time.Time  `json:"date_created"`
	DateUpdated *time.Time `json:"date_updated"`
}
type GetAcademicYearWithPaginationParams struct {
	model.PaginationRequest
	Q string `form:"q"`
}
