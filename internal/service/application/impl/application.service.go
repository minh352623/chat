package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/utils"
	consts "ecom/pkg/const"
	"fmt"
	"time"

	"net/http"
	"strings"

	"go.uber.org/zap"
)

type applicationInfoImpl struct {
	cmsClient httpclient.ICmsClient
}

type statusServiceImpl struct {
	cmsClient httpclient.ICmsClient
}

func NewApplicationInfoImpl(
	cmsClient httpclient.ICmsClient,
) application.IApplicationInfo {
	return &applicationInfoImpl{
		cmsClient: cmsClient,
	}
}

func NewStatusServiceImpl(
	cmsClient httpclient.ICmsClient,
) application.IStatusService {
	return &statusServiceImpl{
		cmsClient: cmsClient,
	}
}
func (a *applicationInfoImpl) GetApplicationInfo(ctx context.Context, params *types.GetAcademicYearWithPaginationParams, isCaches ...bool) (int, []types.ApplicationDto, error) {

	codeResult, applications, err := a.cmsClient.GetAllItems(ctx, &model.GetAllItemsParams{
		Collection: consts.DashboardCollectionApplications,
		Filter:     nil,
		Search:     nil,
	}, isCaches...)
	if err != nil {
		return codeResult, nil, err
	}
	//global.Logger.Info("Applications", zap.Any("applications", applications))
	// convert to application dto
	academicsDtos, err := utils.ConvertTo[[]types.ApplicationDto](applications)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, academicsDtos, nil
}

func (a *applicationInfoImpl) GetApplicationsWithPagination(ctx context.Context, params *types.GetAcademicYearWithPaginationParams) (int, []types.ApplicationDto, error) {
	var filter map[string]interface{}
	if params.Q != "" {
		filter = map[string]interface{}{
			"name": map[string]interface{}{
				"$regex":   params.Q,
				"$options": "i",
			},
		}
	}

	codeResult, applications, err := a.cmsClient.GetAllItems(ctx, &model.GetAllItemsParams{
		Collection: consts.DashboardCollectionApplications,
		Filter:     filter,
		Search:     nil,
	}, false)
	if err != nil {
		return codeResult, nil, err
	}

	applicationDtos, err := utils.ConvertTo[[]types.ApplicationDto](applications)
	if err != nil {
		return codeResult, nil, err
	}

	total := len(applicationDtos)

	if params.Page == nil {
		defaultPage := int64(1)
		params.Page = &defaultPage
	}

	if params.Limit == nil {
		defaultLimit := int64(1000)
		params.Limit = &defaultLimit
	}

	start := int((*params.Page - 1) * *params.Limit)
	if start >= total {
		return total, []types.ApplicationDto{}, nil
	}

	end := start + int(*params.Limit)
	if end > total {
		end = total
	}

	paginatedApplications := applicationDtos[start:end]

	return total, paginatedApplications, nil
}

func (c *applicationInfoImpl) GetApplicationByKey(ctx context.Context, key string) (int, *types.ApplicationDto, error) {
	start := time.Now()
	codeResult, Applications, err := c.GetApplicationInfo(ctx, &types.GetAcademicYearWithPaginationParams{
		PaginationRequest: model.PaginationRequest{
			Page:  nil,
			Limit: nil,
		},
		Q: "",
	}, false)
	if err != nil {
		return codeResult, nil, err
	}
	//global.Logger.Info("Applications", zap.Any("Applications", Applications))
	global.Logger.Info("GetApplicationByKey", zap.Any("time", time.Since(start)))
	for _, application := range Applications {
		if application.MaxFileSize == 0 {
			application.MaxFileSize = 10240
		}
		if strings.EqualFold(application.ApiKey, key) {
			return http.StatusOK, &application, nil
		}
	}

	return http.StatusNotFound, nil, fmt.Errorf("application with key %s not found", key)
}

func (s *statusServiceImpl) GetStatusList(ctx context.Context, params *types.GetStatusParams) (int, []types.StatusDto, error) {
	var filter map[string]interface{}
	if params.Q != "" {
		filter = map[string]interface{}{
			"name": map[string]interface{}{
				"$regex":   params.Q,
				"$options": "i",
			},
		}
	}

	codeResult, statusItems, err := s.cmsClient.GetAllItems(ctx, &model.GetAllItemsParams{
		Collection: consts.DashboardCollectionReelStatus,
		Filter:     filter,
		Search:     nil,
		Params: map[string][]string{
			"sort": {"position"},
		},
	}, false)
	if err != nil {
		return codeResult, nil, err
	}

	statusDtos, err := utils.ConvertTo[[]types.StatusDto](statusItems)
	if err != nil {
		return codeResult, nil, err
	}

	total := len(statusDtos)

	if params.Page == nil || params.Limit == nil {
		return total, statusDtos, nil
	}

	start := int((*params.Page - 1) * *params.Limit)
	if start >= total {
		return total, []types.StatusDto{}, nil
	}

	end := start + int(*params.Limit)
	if end > total {
		end = total
	}

	paginatedStatus := statusDtos[start:end]

	return total, paginatedStatus, nil
}

func (s *statusServiceImpl) GetStatusBySlug(ctx context.Context, slug string) (int, *types.StatusDto, error) {
	codeResult, statusItems, err := s.cmsClient.GetAllItems(ctx, &model.GetAllItemsParams{
		Collection: consts.DashboardCollectionReelStatus,
		Filter: map[string]interface{}{
			"slug": slug,
		},
		Search: nil,
	}, false)
	if err != nil {
		return codeResult, nil, err
	}

	statusDtos, err := utils.ConvertTo[[]types.StatusDto](statusItems)
	if err != nil {
		return codeResult, nil, err
	}

	if len(statusDtos) == 0 {
		return http.StatusNotFound, nil, fmt.Errorf("status with slug %s not found", slug)
	}

	return http.StatusOK, &statusDtos[0], nil
}
