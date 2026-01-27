package application

import (
	"context"
	"ecom/internal/service/application/types"
)

type (
	IApplicationInfo interface {
		GetApplicationInfo(ctx context.Context, params *types.GetAcademicYearWithPaginationParams, isCaches ...bool) (int, []types.ApplicationDto, error)
		GetApplicationByKey(ctx context.Context, key string) (int, *types.ApplicationDto, error)
		GetApplicationsWithPagination(ctx context.Context, params *types.GetAcademicYearWithPaginationParams) (int, []types.ApplicationDto, error)
	}

	IStatusService interface {
		GetStatusList(ctx context.Context, params *types.GetStatusParams) (int, []types.StatusDto, error)
		GetStatusBySlug(ctx context.Context, slug string) (int, *types.StatusDto, error)
	}
)

var (
	localApplicationInfo IApplicationInfo
	localStatusService   IStatusService
)

func InitApplicationInfo(academicYearInfo IApplicationInfo) {
	localApplicationInfo = academicYearInfo
}

func InitStatusService(statusService IStatusService) {
	localStatusService = statusService
}

func ApplicationInfo() IApplicationInfo {
	if localApplicationInfo == nil {
		panic("AcademicYearInfo not initialized")
	}
	return localApplicationInfo
}

func StatusService() IStatusService {
	if localStatusService == nil {
		panic("StatusService not initialized")
	}
	return localStatusService
}
