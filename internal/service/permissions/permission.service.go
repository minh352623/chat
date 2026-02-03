package permissions

import (
	"context"
	"ecom/internal/model"
)

type IPermissionService interface {
	GetPermissionsWithCursor(ctx context.Context, params model.CursorParams) (*model.PermissionCursorResponse, error)
	CreatePermission(ctx context.Context, req model.CreatePermissionRequest) error
	UpdatePermission(ctx context.Context, id string, req model.UpdatePermissionRequest) error
	DeletePermission(ctx context.Context, id string) error
	GetPermissionBySlug(ctx context.Context, slug string) (*model.Permission, error)
}

var (
	localPermissionService IPermissionService
)

func InitPermissionService(service IPermissionService) {
	localPermissionService = service
}

func PermissionService() IPermissionService {
	if localPermissionService == nil {
		panic("PermissionService not initialized")
	}
	return localPermissionService
}
