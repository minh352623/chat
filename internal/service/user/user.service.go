package user

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"

	"github.com/google/uuid"
)

type (
	IUserService interface {
		ListUserByIds(ctx context.Context, ids []string) (*[]vo.UserDto, error)
		GetUserByID(ctx context.Context, id string) (*vo.UserDto, error)
		GetRoleBySlug(ctx context.Context, slug string) (*vo.RoleDto, error)
		GetAllRolesIsContact(ctx context.Context) (*[]vo.RoleDto, error)
		CheckChannelEvent(ctx context.Context, data interface{}) error
		GetComboFilter(ctx context.Context) ([]vo.GetUserComboFilterResponse, error)
		GetUserIdsForNotification(ctx context.Context, req *model.ConditionDto) ([]uuid.UUID, error)
		GetUserFromComboFilter(ctx context.Context, req *model.ConditionDto, params *model.PaginationRequest) (*vo.UsersPaginationResponse, error)
	}
)

var (
	localUserService IUserService
)

func InitUserService(userService IUserService) {
	localUserService = userService
}

func UserService() IUserService {
	if localUserService == nil {
		panic("UserService not initialized")
	}
	return localUserService
}
