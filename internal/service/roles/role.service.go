package roles

import (
	"context"
	"ecom/internal/model"
)

type IRoleService interface {
	GetRolesWithCursor(ctx context.Context, params model.CursorParams) (*model.RoleCursorResponse, error)
	CreateRole(ctx context.Context, req model.CreateRoleRequest) error
	UpdateRole(ctx context.Context, id string, req model.UpdateRoleRequest) error
	DeleteRole(ctx context.Context, id string) error
	AssignRole(ctx context.Context, userID, roleID string) error
	RevokeRole(ctx context.Context, userID, roleID string) error
	GetUserRoles(ctx context.Context, userID string) ([]model.Role, error)
}

var (
	localRoleService IRoleService
)

func InitRoleService(service IRoleService) {
	localRoleService = service
}

func RoleService() IRoleService {
	if localRoleService == nil {
		panic("RoleService not initialized")
	}
	return localRoleService
}
