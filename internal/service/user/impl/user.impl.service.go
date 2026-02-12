package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"ecom/internal/vo"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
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
	userRepo   repo.IUserRepository
	roleRepo   repo.RoleRepository
}

func NewUserImplService(appService application.IApplicationInfo, logger *slog.Logger) user.IUserService {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	return &userImplService{
		appService: appService,
		logger:     logger,
		userRepo:   repo.NewUserRepository(db),
		roleRepo:   repo.NewRoleRepository(db),
	}
}

func (h *userImplService) GetAverageWatchTime(ctx context.Context, userID string) (*dtos.AverageWatchTimeResponse, error) {
	gatewayURL := global.Config.Service.VideoTrackingEventGw
	if gatewayURL == "" {
		global.Logger.Error("Video tracking event gateway URL not configured")
		return nil, errors.New("video tracking event gateway URL not configured")
	}

	url := gatewayURL + "/average-watch-time/" + userID

	auth := global.Config.Service.VideoTrackingEventApiKey

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return nil, err
	}

	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := global.Http.Do(req)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		global.Logger.Error("HTTP request failed", zap.Int("status_code", resp.StatusCode))
		return nil, errors.New("failed to get average watch time")
	}

	var result dtos.AverageWatchTimeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		global.Logger.Error("Failed to decode response", zap.Error(err))
		return nil, err
	}

	global.Logger.Info("Successfully retrieved average watch time", zap.String("userID", userID))
	return &result, nil
}

func (h *userImplService) GetAverageWatchTimeForUsers(ctx context.Context, userIds []string) (*dtos.AverageWatchTimeUsersResponse, error) {
	gatewayURL := global.Config.Service.VideoTrackingEventGw
	if gatewayURL == "" {
		global.Logger.Error("Video tracking event gateway URL not configured")
		return nil, errors.New("video tracking event gateway URL not configured")
	}

	userIdsJSON, err := json.Marshal(userIds)
	if err != nil {
		global.Logger.Error("Failed to marshal user IDs", zap.Error(err))
		return nil, err
	}

	encodedUserIds := url.QueryEscape(string(userIdsJSON))

	url := gatewayURL + "/average-watch-time/users?userIds=" + encodedUserIds

	auth := global.Config.Service.VideoTrackingEventApiKey

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		global.Logger.Error("Failed to create HTTP request ", zap.Error(err))
		return nil, err
	}

	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := global.Http.Do(req)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		global.Logger.Error("HTTP request failed", zap.Int("status_code", resp.StatusCode))
		return nil, errors.New("failed to get average watch time for users")
	}

	var result dtos.AverageWatchTimeUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		global.Logger.Error("Failed to decode response", zap.Error(err))
		return nil, err
	}

	global.Logger.Info("Successfully retrieved average watch time for users", zap.Strings("userIds", userIds))
	return &result, nil
}

func (h *userImplService) ListUsers(ctx context.Context, page, limit int64) (*vo.UsersPaginationResponse, error) {
	users, total, err := h.userRepo.FindAllWithPagination(ctx, page, limit)
	if err != nil {
		global.Logger.Error("Failed to list users", zap.Error(err))
		return nil, ErrDatabaseError
	}

	userDtos := make([]dtos.UserBaseInfo, 0, len(users))
	for _, u := range users {
		var role *model.Role

		userRoles, err := h.roleRepo.FindUserRoles(ctx, u.ID)
		if err == nil && len(userRoles) > 0 {
			userRole := userRoles[0]

			roleInfo, err := h.roleRepo.FindByID(ctx, userRole.RoleID)
			if err == nil {
				role = roleInfo
			} else {
				global.Logger.Error("Failed to fetch role info", zap.String("roleID", userRole.RoleID), zap.Error(err))
			}
		} else if err != nil {
			global.Logger.Error("Failed to fetch user roles", zap.String("userID", u.ID), zap.Error(err))
		}

		userDtos = append(userDtos, dtos.UserBaseInfo{
			ID:          u.ID,
			Username:    u.Username,
			Password:    u.Password,
			Email:       u.Email,
			SSOId:       u.SSOId,
			IsDeleted:   u.IsDeleted,
			RoleID:      u.RoleID,
			Avatar:      u.Avatar,
			FirstName:   u.FirstName,
			LastName:    u.LastName,
			Gender:      u.Gender,
			CreatedAt:   u.CreatedAt,
			UpdatedAt:   u.UpdatedAt,
			Permissions: u.Permissions,
			Role:        role,
		})
	}

	totalPages := (total + limit - 1) / limit

	return &vo.UsersPaginationResponse{
		Pagination: model.PaginationResponse{
			PaginationRequest: model.PaginationRequest{
				Page:  &page,
				Limit: &limit,
			},
			TotalPages:   totalPages,
			TotalRecords: total,
		},
		Users: userDtos,
	}, nil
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
