package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/cache_refresh_trigger"
	consts "ecom/pkg/const"

	"go.uber.org/zap"
)

type cacheRefreshTriggerImpl struct {
}

func NewCacheRefreshTriggerImpl() cache_refresh_trigger.ICacheRefreshTrigger {
	return &cacheRefreshTriggerImpl{}
}

func (c *cacheRefreshTriggerImpl) TriggerCacheRefresh(ctx context.Context, collectionName string) error {
	// get collection from database
	global.Logger.Info("TriggerCacheRefresh", zap.String("collectionName", collectionName))
	switch collectionName {
	case string(consts.DashboardCollectionApplications):
		application.ApplicationInfo().GetApplicationInfo(ctx, &types.GetAcademicYearWithPaginationParams{
			PaginationRequest: model.PaginationRequest{
				Page:  nil,
				Limit: nil,
			},
			Q: "",
		})
	}

	return nil
}
