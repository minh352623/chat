package dtos

import (
	"ecom/internal/model"
)

type CategoryPaginationParams struct {
	model.PaginationRequest
	Q string `form:"q"`
}
