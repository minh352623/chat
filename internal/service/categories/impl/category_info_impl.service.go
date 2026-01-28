package impl

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/service/application/types"
	"ecom/internal/service/categories"
	"ecom/internal/service/categories/dtos"
	"ecom/internal/utils"
	consts "ecom/pkg/const"
)

type categoryInfoImpl struct {
	cmsClient httpclient.ICmsClient
}

func NewCategoryInfoImpl(
	cmsClient httpclient.ICmsClient,
) categories.ICategoryInfo {
	return &categoryInfoImpl{
		cmsClient: cmsClient,
	}
}

func (a *categoryInfoImpl) GetAllCategoriesActive(ctx context.Context, params *dtos.CategoryPaginationParams) (*dtos.CategoryPaginationResponse, error) {
	var filter map[string]interface{}
	if params.Q != "" {
		filter = map[string]interface{}{
			"name": map[string]interface{}{
				"$regex":   params.Q,
				"$options": "i",
			},
		}
	}

	_, listCategory, err := a.cmsClient.GetAllItems(ctx, &model.GetAllItemsParams{
		Collection: consts.DashboardCollectionCategory,
		Filter:     filter,
		Search:     nil,
	}, false)
	if err != nil {
		return nil, err
	}

	categoryDtos, err := utils.ConvertTo[[]dtos.Category](listCategory)
	if err != nil {
		return nil, err
	}

	total := len(categoryDtos)

	if params.Page == nil {
		defaultPage := int64(1)
		params.Page = &defaultPage
	}
	if params.Limit == nil {
		defaultPage := int64(50)
		params.Limit = &defaultPage
	}
	start := int((*params.Page - 1) * *params.Limit)
	if start >= total {
		return &dtos.CategoryPaginationResponse{}, nil
	}

	end := start + int(*params.Limit)
	if end > total {
		end = total
	}

	totalPages := (total + int(*params.Limit) - 1) / int(*params.Limit)

	paginatedResponse := dtos.CategoryPaginationResponse{
		Categories: categoryDtos[start:end],
		Pagination: types.PaginationMeta{
			CurrentPage: int(*params.Page),
			PageSize:    int(*params.Limit),
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNext:     int(*params.Page) < totalPages,
			HasPrev:     *params.Page > 1,
		},
	}

	return &paginatedResponse, nil
}
