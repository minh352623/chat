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
)

var (
	localApplicationInfo IApplicationInfo
)

func InitApplicationInfo(academicYearInfo IApplicationInfo) {
	localApplicationInfo = academicYearInfo
}

func ApplicationInfo() IApplicationInfo {
	if localApplicationInfo == nil {
		panic("AcademicYearInfo not initialized")
	}
	return localApplicationInfo
}
