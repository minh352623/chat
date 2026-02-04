package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"ecom/internal/vo"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// HTTP methods
	HTTPMethodGet  = "GET"
	HTTPMethodPost = "POST"

	// URL patterns
	UsersEndpoint         = "/internal/users"
	RolesEndpoint         = "/internal/roles"
	NotificationsEndpoint = "/internal/notifications"

	// Query parameters
	QueryParamEmail           = "email"
	QueryParamInstitutionSlug = "institution_slug"
	QueryParamIsContact       = "is_contact"
	QueryParamPage            = "page"
	QueryParamLimit           = "limit"

	// Response data key
	ResponseDataKey = "data"
)

type userImplService struct {
	appService application.IApplicationInfo
	logger     *slog.Logger
}

func NewUserImplService(appService application.IApplicationInfo, logger *slog.Logger) user.IUserService {
	return &userImplService{
		appService: appService,
		logger:     logger,
	}
}

func (us *userImplService) GetUserByID(ctx context.Context, id string, key string) (*vo.UserDto, error) {
	// Guard clause: validate input
	if id == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}

	start := time.Now()
	defer func() {
		us.logger.Info("GetUserByID completed", "duration", time.Since(start))
	}()

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	url := fmt.Sprintf("%s%s/%s", applicationInfo.Url, UsersEndpoint, id)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: HTTPMethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	userDto := &vo.UserDto{}
	if err := utils.UnmarshalResponse(data, userDto); err != nil {
		us.logger.Error("failed to unmarshal user data", "error", err)
		return nil, fmt.Errorf("failed to parse user data: %w", err)
	}

	return userDto, nil
}

func (us *userImplService) ListUserByIds(ctx context.Context, ids []string, key string) (*[]vo.UserDto, error) {
	// Guard clause: validate input
	if len(ids) == 0 {
		return nil, fmt.Errorf("user IDs list cannot be empty")
	}
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	url := fmt.Sprintf("%s%s/ids", applicationInfo.Url, UsersEndpoint)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: HTTPMethodPost,
		Data: map[string]interface{}{
			"ids": ids,
		},
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	userDto := []vo.UserDto{}
	if err := utils.UnmarshalResponse(data, &userDto); err != nil {
		us.logger.Error("failed to unmarshal user list data", "error", err)
		return nil, fmt.Errorf("failed to parse user list data: %w", err)
	}

	return &userDto, nil
}

func (us *userImplService) GetRoleBySlug(ctx context.Context, slug string, key string) (*vo.RoleDto, error) {
	// Guard clause: validate input
	if slug == "" {
		return nil, fmt.Errorf("role slug cannot be empty")
	}
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	url := fmt.Sprintf("%s%s/slug/%s", applicationInfo.Url, RolesEndpoint, slug)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: HTTPMethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	roleDto := &vo.RoleDto{}
	if err := utils.UnmarshalResponse(data, roleDto); err != nil {
		us.logger.Error("failed to unmarshal role data", "error", err)
		return nil, fmt.Errorf("failed to parse role data: %w", err)
	}

	return roleDto, nil
}

func (us *userImplService) GetAllRolesIsContact(ctx context.Context, key string, email string) (*[]vo.RoleDto, error) {
	// Guard clause: validate input
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}
	if email == "" {
		return nil, fmt.Errorf("email or institution slug cannot be empty")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	// Build URL with query parameters using helper method
	params := map[string]string{
		QueryParamIsContact: "true",
	}

	if strings.Contains(email, "@") {
		params[QueryParamEmail] = email
	} else {
		params[QueryParamInstitutionSlug] = email
	}

	url := utils.BuildURL(applicationInfo.Url, RolesEndpoint, params)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: HTTPMethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	roles := []vo.RoleDto{}
	if err := utils.UnmarshalResponse(data, &roles); err != nil {
		us.logger.Error("failed to unmarshal roles data", "error", err)
		return nil, fmt.Errorf("failed to parse roles data: %w", err)
	}

	return &roles, nil
}

// GetComboFilter implements user.IUserService.
func (us *userImplService) GetComboFilter(ctx context.Context, key string) ([]vo.GetUserComboFilterResponse, error) {
	// Guard clause: validate input
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	url := fmt.Sprintf("%s%s/combo-filter", applicationInfo.Url, UsersEndpoint)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: HTTPMethodGet,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	comboFilters, err := utils.ConvertTo[[]vo.GetUserComboFilterResponse](data)
	if err != nil {
		us.logger.Error("failed to convert combo filter data", "error", err)
		return nil, fmt.Errorf("failed to parse combo filter data: %w", err)
	}

	return comboFilters, nil
}

// GetUserIdsForNotification implements user.IUserService.
func (us *userImplService) GetUserIdsForNotification(ctx context.Context, req *model.ConditionDto, key string, requiredStr string) ([]uuid.UUID, error) {
	// Guard clause: validate input
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}
	if requiredStr == "" {
		return nil, fmt.Errorf("email or institution slug cannot be empty")
	}
	if req == nil {
		return nil, fmt.Errorf("condition request cannot be nil")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	// Build URL with query parameters
	params := map[string]string{}
	if strings.Contains(requiredStr, "@") {
		params[QueryParamEmail] = requiredStr
	} else {
		params[QueryParamInstitutionSlug] = requiredStr
	}

	url := utils.BuildURL(applicationInfo.Url, NotificationsEndpoint+"/user-ids", params)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   req,
		Method: HTTPMethodPost,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	userIds, err := utils.ConvertTo[[]uuid.UUID](data)
	if err != nil {
		us.logger.Error("failed to convert user IDs data", "error", err)
		return nil, fmt.Errorf("failed to parse user IDs data: %w", err)
	}

	return userIds, nil
}

// GetUserFromComboFilter implements user.IUserService.
func (us *userImplService) GetUserFromComboFilter(ctx context.Context, req *model.ConditionDto, params *model.PaginationRequest, key string) (*vo.UsersPaginationResponse, error) {
	// Guard clause: validate input
	if key == "" {
		return nil, fmt.Errorf("application key cannot be empty")
	}
	if req == nil {
		return nil, fmt.Errorf("condition request cannot be nil")
	}

	_, applicationInfo, err := us.appService.GetApplicationByKey(ctx, key)
	if err != nil {
		us.logger.Error("failed to get application by key", "key", key, "error", err)
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	// Build URL with pagination parameters
	baseURL := fmt.Sprintf("%s%s/combo-filter", applicationInfo.Url, UsersEndpoint)
	queryParams := map[string]string{}

	if params.Page != nil {
		queryParams[QueryParamPage] = fmt.Sprintf("%d", *params.Page)
	}

	if params.Limit != nil {
		queryParams[QueryParamLimit] = fmt.Sprintf("%d", *params.Limit)
	}

	url := utils.BuildURL(baseURL, "", queryParams)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   req,
		Method: HTTPMethodPost,
	}, applicationInfo.BasicAuth)
	if err != nil {
		us.logger.Error("HTTP request failed", "url", url, "error", err)
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	data, err := request.FormatResponse(res, ResponseDataKey)
	if err != nil {
		us.logger.Error("failed to format response", "error", err)
		return nil, fmt.Errorf("failed to format response: %w", err)
	}

	users, err := utils.ConvertTo[vo.UsersPaginationResponse](data)
	if err != nil {
		us.logger.Error("failed to convert users pagination data", "error", err)
		return nil, fmt.Errorf("failed to parse users pagination data: %w", err)
	}

	return &users, nil
}
