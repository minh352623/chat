package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"ecom/internal/vo"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type userImplService struct {
}

func NewUserImplService() user.IUserService {
	return &userImplService{}
}

func (s *userImplService) GetUserByID(ctx context.Context, id string, key string) (*vo.UserDto, error) {
	start := time.Now()
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/internal/users/%s", applicationInfo.Url, id)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetUserByID", zap.Error(err))
		global.Logger.Info("GetUserByID", zap.Any("time", time.Since(start)))
		return nil, err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetUserByID", zap.Error(err))
		global.Logger.Info("GetUserByID", zap.Any("time", time.Since(start)))
		return nil, err
	}
	userDto := &vo.UserDto{}
	dataBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("GetUserByID", zap.Error(err))
		global.Logger.Info("GetUserByID", zap.Any("time", time.Since(start)))
		return nil, err
	}
	err = json.Unmarshal(dataBytes, userDto)
	if err != nil {
		global.Logger.Error("GetUserByID", zap.Error(err))
		global.Logger.Info("GetUserByID", zap.Any("time", time.Since(start)))
		return nil, err
	}
	global.Logger.Info("GetUserByID", zap.Any("time", time.Since(start)))
	return userDto, nil
}

func (s *userImplService) ListUserByIds(ctx context.Context, ids []string, key string) (*[]vo.UserDto, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/internal/users/ids", applicationInfo.Url)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodPost,
		Data: map[string]interface{}{
			"ids": ids,
		},
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetUserByIDs", zap.Error(err))
		return nil, err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetUserByIDs", zap.Error(err))
		return nil, err
	}
	userDto := []vo.UserDto{}
	dataBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("GetUserByIDs", zap.Error(err))
		return nil, err
	}
	err = json.Unmarshal(dataBytes, &userDto)
	if err != nil {
		global.Logger.Error("GetUserByIDs", zap.Error(err))
		return nil, err
	}
	return &userDto, nil
}

func (s *userImplService) GetRoleBySlug(ctx context.Context, slug string, key string) (*vo.RoleDto, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/internal/roles/slug/%s", applicationInfo.Url, slug)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetRoleBySlug", zap.Error(err))
		return nil, err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetRoleBySlug", zap.Error(err))
		return nil, err
	}
	roleDto := &vo.RoleDto{}
	dataBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("GetRoleBySlug", zap.Error(err))
		return nil, err
	}
	err = json.Unmarshal(dataBytes, roleDto)
	if err != nil {
		global.Logger.Error("GetRoleBySlug", zap.Error(err))
		return nil, err
	}
	return roleDto, nil
}

func (s *userImplService) GetAllRolesIsContact(ctx context.Context, key string, email string) (*[]vo.RoleDto, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := ""

	if strings.Contains(email, "@") {
		url = fmt.Sprintf("%s/internal/roles?is_contact=true&email=%s", applicationInfo.Url, email)
	} else {
		url = fmt.Sprintf("%s/internal/roles?is_contact=true&institution_slug=%s", applicationInfo.Url, email)
	}

	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}
	roles := []vo.RoleDto{}
	dataBytes, err := json.Marshal(data)
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}
	err = json.Unmarshal(dataBytes, &roles)
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}
	return &roles, nil
}

// GetComboFilter implements user.IUserService.
func (s *userImplService) GetComboFilter(ctx context.Context, key string) ([]vo.GetUserComboFilterResponse, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/internal/users/combo-filter", applicationInfo.Url)

	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}

	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}

	comboFilters, err := utils.ConvertTo[[]vo.GetUserComboFilterResponse](data)
	if err != nil {
		global.Logger.Error("GetComboFilter", zap.Error(err))
		return nil, err
	}

	return comboFilters, nil
}

// GetUserIdsForNotification implements user.IUserService.
func (s *userImplService) GetUserIdsForNotification(ctx context.Context, req *model.ConditionDto, key string, requiredStr string) ([]uuid.UUID, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := ""

	if strings.Contains(requiredStr, "@") {
		url = fmt.Sprintf("%s/internal/notifications/user-ids?email=%s", applicationInfo.Url, requiredStr)
	} else {
		url = fmt.Sprintf("%s/internal/notifications/user-ids?institution_slug=%s", applicationInfo.Url, requiredStr)
	}

	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   req,
		Method: http.MethodPost,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetUserIdsForNotification", zap.Error(err))
		return nil, err
	}

	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetAllRolesIsContact", zap.Error(err))
		return nil, err
	}

	userIds, err := utils.ConvertTo[[]uuid.UUID](data)
	if err != nil {
		global.Logger.Error("GetUserIdsForNotification", zap.Error(err))
		return nil, err
	}

	return userIds, nil
}

// GetUserFromComboFilter implements user.IUserService.
func (s *userImplService) GetUserFromComboFilter(ctx context.Context, req *model.ConditionDto, params *model.PaginationRequest, key string) (*vo.UsersPaginationResponse, error) {
	_, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/internal/users/combo-filter", applicationInfo.Url)

	if params.Page != nil {
		url = fmt.Sprintf("%s?page=%d", url, *params.Page)
	}

	if params.Limit != nil {
		url = fmt.Sprintf("%s&limit=%d", url, *params.Limit)
	}

	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   req,
		Method: http.MethodPost,
	}, applicationInfo.BasicAuth)
	if err != nil {
		global.Logger.Error("GetUserFromComboFilter", zap.Error(err))
		return nil, err
	}

	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("GetUserFromComboFilter", zap.Error(err))
		return nil, err
	}

	users, err := utils.ConvertTo[vo.UsersPaginationResponse](data)
	if err != nil {
		global.Logger.Error("GetUserFromComboFilter", zap.Error(err))
		return nil, err
	}

	return &users, nil
}
