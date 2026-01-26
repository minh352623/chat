package categories

import (
	"ecom/global"
	"ecom/internal/service/categories"
	dtos2 "ecom/internal/service/categories/dtos"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CategoryController struct {
}

var Category = new(CategoryController)

// Categories godoc
// @Summary Paginated categories
// @Description Paginated categories
// @Tags Dashboard - Categories
// @Accept json
// @Produce json
// @Security bearerToken
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10)"
// @Param q query string false "Search query"
// @Params query query dtos2.CategoryPaginationParams
// @Success 200 {object} response.ResponseData{data=dtos2.CategoryPaginationResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /categories/dashboard [get]
func (c *CategoryController) Categories(ctx *gin.Context) {
	var params dtos2.CategoryPaginationParams

	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	if err := ctx.ShouldBindQuery(&params); err != nil {
		global.Logger.Error("Failed to bind query parameters", zap.Error(err))
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if params.Page == nil {
		page := int64(1)
		params.Page = &page
	}
	if params.Limit == nil {
		limit := int64(10)
		params.Limit = &limit
	}

	if *params.Page < 1 {
		response.ErrorResponse(ctx, response.InvalidRequest, "Page must be greater than 0")
		return
	}
	if *params.Limit < 1 || *params.Limit > 100 {
		response.ErrorResponse(ctx, response.InvalidRequest, "Limit must be between 1 and 100")
		return
	}

	categoriesInfo, err := categories.CategoryInfo().GetAllCategoriesActive(ctx, &params)
	if err != nil {
		global.Logger.Error("Failed to get applications", zap.Error(err))
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to retrieve applications")
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, categoriesInfo)
}
