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

	"net/http"
	"strings"

	"go.uber.org/zap"
)

type applicationInfoImpl struct {
	cmsClient httpclient.ICmsClient
}

func NewApplicationInfoImpl(
	cmsClient httpclient.ICmsClient,
) application.IApplicationInfo {
	return &applicationInfoImpl{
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
	// convert to application dto
	academicsDtos, err := utils.ConvertTo[[]types.ApplicationDto](applications)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, academicsDtos, nil
}

func (c *applicationInfoImpl) GetAcademicYearInfoByKey(ctx context.Context, key string) (int, *types.ApplicationDto, error) {
	codeResult, Applications, err := c.GetApplicationInfo(ctx, &types.GetAcademicYearWithPaginationParams{
		PaginationRequest: model.PaginationRequest{
			Page:  nil,
			Limit: nil,
		},
		Q: "",
	})
	if err != nil {
		return codeResult, nil, err
	}
	global.Logger.Info("Applications", zap.Any("Applications", Applications))

	for _, application := range Applications {
		if strings.EqualFold(application.ApiKey, key) {
			return http.StatusOK, &application, nil
		}
	}

	return http.StatusNotFound, nil, fmt.Errorf("application with key %s not found", key)
}
