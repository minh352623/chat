package dtos

import "ecom/internal/service/application/types"

type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description" binding:"omitempty"`
}

type CategoryPaginationResponse struct {
	Categories []Category           `json:"categories"`
	Pagination types.PaginationMeta `json:"pagination"`
}
