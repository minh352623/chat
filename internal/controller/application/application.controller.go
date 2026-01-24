package application

import (
	"ecom/global"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var Application = new(ApplicationController)

type ApplicationController struct{}

func NewApplicationController() *ApplicationController {
	return &ApplicationController{}
}

// GetApplications godoc
// @Summary Get all applications with pagination
// @Description Get list of applications with pagination support for platform/dashboard
// @Tags Platform - Applications
// @Accept json
// @Produce json
// @Security bearerToken
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10)"
// @Param q query string false "Search query"
// @Success 200 {object} response.ResponseData{data=types.PaginatedApplicationsResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /platform/dashboard/applications [get]
func (c *ApplicationController) GetApplications(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params types.GetAcademicYearWithPaginationParams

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

	total, applications, err := application.ApplicationInfo().GetApplicationsWithPagination(ctx, &params)
	if err != nil {
		global.Logger.Error("Failed to get applications", zap.Error(err))
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to retrieve applications")
		return
	}

	totalPages := (total + int(*params.Limit) - 1) / int(*params.Limit)

	paginatedResponse := types.PaginatedApplicationsResponse{
		Applications: applications,
		Pagination: types.PaginationMeta{
			CurrentPage: int(*params.Page),
			PageSize:    int(*params.Limit),
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNext:     int(*params.Page) < totalPages,
			HasPrev:     *params.Page > 1,
		},
	}

	response.SuccessResponse(ctx, http.StatusOK, paginatedResponse)
}

// GetApplicationByKey godoc
// @Summary Get application by API key
// @Description Get a specific application by its API key
// @Tags Platform - Applications
// @Accept json
// @Produce json
// @Security bearerToken
// @Param key path string true "Application API key"
// @Success 200 {object} response.ResponseData{data=types.ApplicationDto}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /platform/dashboard/applications/{key} [get]
func (c *ApplicationController) GetApplicationByKey(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	key := ctx.Param("key")
	if key == "" {
		response.ErrorResponse(ctx, response.InvalidRequest, "API key is required")
		return
	}

	statusCode, application, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		if statusCode == http.StatusNotFound {
			response.ErrorResponse(ctx, response.NotFound, err.Error())
		} else {
			global.Logger.Error("Failed to get application by key", zap.Error(err))
			response.ErrorResponse(ctx, response.InternalServerError, "Failed to retrieve application")
		}
		return
	}

	response.SuccessResponse(ctx, statusCode, application)
}
