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
		ListUsers(ctx context.Context, page, limit int64) (*vo.UsersPaginationResponse, error)
		GetAverageWatchTime(ctx context.Context, userID string) (*dtos.AverageWatchTimeResponse, error)
		GetAverageWatchTimeForUsers(ctx context.Context, userIds []string) (*dtos.AverageWatchTimeUsersResponse, error)
	}

	IUserHandler interface {
		Register(ctx context.Context, req *dtos.RegisterDTO) (*dtos.RegisterResDTO, error)
		GetUserProfile(ctx context.Context, userID string) (*dtos.UserBaseInfo, error)
		UpdateUserProfile(ctx context.Context, userID string, req *dtos.UpdateProfileDTO) (*dtos.UserBaseInfo, error)
	}

	ITokenHandler interface {
		RequestAccessToken(ctx context.Context, req *dtos.LoginRequestDTO) (*dtos.TokenResponseDTO, error)
		RefreshAccessToken(ctx context.Context, req *dtos.RefreshTokenRequestDTO) (*dtos.TokenResponseDTO, error)
		ValidateAccessToken(ctx context.Context, token string) (*dtos.TokenValidationDTO, error)
		Logout(ctx context.Context, token string) error
	}
)

var (
	localUserService    IUserService
	localUserHandler    IUserHandler
	localAccountHandler ITokenHandler
)

func InitUserService(userService IUserService) {
	localUserService = userService
}

func InitUserHandler(userHandler IUserHandler) {
	localUserHandler = userHandler
}

func InitAccountHandler(accountHandler ITokenHandler) {
	localAccountHandler = accountHandler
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

func AccountHandler() ITokenHandler {
	if localAccountHandler == nil {
		panic("AccountHandler not initialized")
	}
	return localAccountHandler
}
