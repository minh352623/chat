package user

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/user/dtos"
	"ecom/internal/vo"

	"github.com/google/uuid"
)

type (
	IUserService interface {
		ListUserByIds(ctx context.Context, ids []string, key string) (*[]vo.UserDto, error)
		GetUserByID(ctx context.Context, id string, key string) (*vo.UserDto, error)
		GetRoleBySlug(ctx context.Context, slug string, key string) (*vo.RoleDto, error)
		GetAllRolesIsContact(ctx context.Context, key string, email string) (*[]vo.RoleDto, error)
		GetComboFilter(ctx context.Context, key string) ([]vo.GetUserComboFilterResponse, error)
		GetUserIdsForNotification(ctx context.Context, req *model.ConditionDto, key string, requiredStr string) ([]uuid.UUID, error)
		GetUserFromComboFilter(ctx context.Context, req *model.ConditionDto, params *model.PaginationRequest, key string) (*vo.UsersPaginationResponse, error)
	}

	IUserHandler interface {
		Register(ctx context.Context, req *dtos.RegisterDTO) (*dtos.UserBaseInfo, error)
	}
)

var (
	localUserService IUserService
	localUserHandler IUserHandler
)

func InitUserService(userService IUserService) {
	localUserService = userService
}

func InitUserHandler(userHandler IUserHandler) {
	localUserHandler = userHandler
}

func UserService() IUserService {
	if localUserService == nil {
		panic("UserService not initialized")
	}
	return localUserService
}

func UserHandler() IUserHandler {
	if localUserHandler == nil {
		panic("UserHandler not initialized")
	}
	return localUserHandler
}
