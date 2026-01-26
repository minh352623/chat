package categories

import (
	"context"
	"ecom/internal/service/categories/dtos"
)

type (
	ICategoryInfo interface {
		GetAllCategoriesActive(ctx context.Context, params *dtos.CategoryPaginationParams) (*dtos.CategoryPaginationResponse, error)
	}
)

var (
	localCategoryInfo ICategoryInfo
)

func InitCategoryInfo(categoryInfo ICategoryInfo) {
	localCategoryInfo = categoryInfo
}

func CategoryInfo() ICategoryInfo {
	if localCategoryInfo == nil {
		panic("CategoryService not initialized")
	}
	return localCategoryInfo
}
