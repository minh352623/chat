package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/peertube"
	"ecom/internal/service/r2"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/internal/vo"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"ecom/internal/httpclient"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidEmailFormat       = errors.New("invalid email format")
	ErrUsernameAlreadyExists    = errors.New("username already exists")
	ErrEmailAlreadyExists       = errors.New("email already exists")
	ErrEmailUserDeleted         = errors.New("email exists but user is deleted")
	ErrPasswordProcessingFailed = errors.New("failed to process password")
	ErrUserCreationFailed       = errors.New("failed to create user")
	ErrUserNotFound             = errors.New("user not found")
	ErrDatabaseError            = errors.New("database error")
	ErrUserAccountDeleted       = errors.New("user account is deleted")
	ErrAvatarUploadFailed       = errors.New("failed to upload avatar")
	ErrInvalidImageFormat       = errors.New("invalid image format")
	ErrAvatarR2UploadFailed     = errors.New("failed to upload avatar to R2")
)

type userImplHandler struct {
	mdb            *mongo.Client
	peertubeClient *httpclient.PeerTubeClient
	userRepo       repo.IUserRepository
	roleRepo       repo.RoleRepository
}

func NewUserImplHandler() user.IUserHandler {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	return &userImplHandler{
		mdb:            global.MongoDB,
		peertubeClient: httpclient.NewPeerTubeClient(),
		userRepo:       repo.NewUserRepository(db),
		roleRepo:       repo.NewRoleRepository(db),
	}
}

func (h *userImplHandler) Register(ctx context.Context, req *dtos.RegisterDTO) (*dtos.RegisterResDTO, error) {
	// Validate email format
	if !isValidEmail(req.Email) {
		return nil, ErrInvalidEmailFormat
	}

	// Check if username already exists
	existingUser, err := h.userRepo.FindByUsernameAndEmail(ctx, req.Username)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		global.Logger.Error("Failed to check existing username", zap.Error(err))
		return nil, ErrDatabaseError
	}
	if existingUser != nil {
		return nil, ErrUsernameAlreadyExists
	}

	// Check if email already exists
	existingEmailUser, err := h.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		global.Logger.Error("Failed to check existing email", zap.Error(err))
		return nil, ErrDatabaseError
	}
	if existingEmailUser != nil {
		if existingEmailUser.IsDeleted {
			return nil, ErrEmailUserDeleted
		}
		return nil, ErrEmailAlreadyExists
	}

	// Encrypt password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		global.Logger.Error("Failed to hash password", zap.Error(err))
		return nil, ErrPasswordProcessingFailed
	}

	// Create userArgs
	userArgs := &dtos.UserBaseInfo{
		ID:        uuid.NewString(),
		Username:  req.Username,
		Password:  string(hashedPassword),
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsDeleted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		//Provider:  &req.Provider,
	}

	if req.Gender != nil {
		userArgs.Gender = *req.Gender
	}

	err = h.userRepo.Create(ctx, userArgs)
	if err != nil {
		global.Logger.Error("Failed to create user", zap.Error(err))
		return nil, ErrUserCreationFailed
	}

	// Create PeerTube userArgs
	peertubeUserReq := model.JwtPayloadKc{
		FamilyName: userArgs.FirstName,
		GivenName:  userArgs.LastName,
		Email:      userArgs.Email,
		Sub:        uuid.MustParse(userArgs.ID),
	}

	_, err = peertube.PeerTubeService().GetOrCreatePeerTubeUserForDashboard(ctx, peertubeUserReq, 0)
	if err != nil {
		global.Logger.Error("Failed to create PeerTube userArgs", zap.Error(err))
	} else {
		global.Logger.Info("PeerTube userArgs created successfully")
	}

	userAccessToken, err := user.AccountHandler().RequestAccessToken(ctx, &dtos.LoginRequestDTO{
		Username: userArgs.Username,
		Password: req.Password,
	})
	if err != nil {
		global.Logger.Error("Failed to request access token", zap.Error(err))
		return nil, err
	}
	global.Logger.Info("User created successfully")
	return &dtos.RegisterResDTO{
		UserBaseInfo:     *userArgs,
		TokenResponseDTO: *userAccessToken,
	}, nil
}

func (h *userImplHandler) GetUserProfile(ctx context.Context, userID string) (*dtos.UserBaseInfo, error) {
	userInfo, err := h.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			global.Logger.Error("User not found", zap.String("userID", userID))
			return nil, ErrUserNotFound
		}
		global.Logger.Error("Failed to find user", zap.Error(err))
		return nil, ErrDatabaseError
	}

	if userInfo.IsDeleted {
		return nil, ErrUserAccountDeleted
	}

	// Fetch user roles and permissions
	userRoles, err := h.roleRepo.FindUserRoles(ctx, userID)
	if err != nil {
		global.Logger.Error("Failed to fetch user roles", zap.String("userID", userID), zap.Error(err))
		// Continue without permissions if role fetch fails
		userInfo.Permissions = []string{}
		return userInfo, nil
	}

	if len(userRoles) == 0 {
		userInfo.Permissions = []string{}
		return userInfo, nil
	}

	// Extract role IDs
	var roleIDs []string
	for _, userRole := range userRoles {
		roleIDs = append(roleIDs, userRole.RoleID)
	}

	// Get roles with permissions
	roles, err := h.roleRepo.GetPermissionsByRoleIDs(ctx, roleIDs)
	if err != nil {
		global.Logger.Error("Failed to fetch role permissions", zap.String("userID", userID), zap.Error(err))
		userInfo.Permissions = []string{}
		return userInfo, nil
	}

	// Extract all permissions from roles
	var allPermissions []string
	permissionMap := make(map[string]bool) // Use map to avoid duplicates

	for _, role := range roles {
		// Check if role is Super Admin (bypass check) - Optional but common
		if role.Slug == "super_admin" {
			// Super admin has all permissions, you can define a special permission set
			allPermissions = append(allPermissions, "super_admin")
		}

		for _, permission := range role.Permissions {
			if !permissionMap[permission] {
				permissionMap[permission] = true
				allPermissions = append(allPermissions, permission)
			}
		}
	}

	userInfo.Permissions = allPermissions
	return userInfo, nil
}

func (h *userImplHandler) UpdateUserProfile(ctx context.Context, userID string, req *dtos.UpdateProfileDTO) (*dtos.UserBaseInfo, error) {
	userInfo, err := h.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			global.Logger.Error("User not found", zap.String("userID", userID))
			return nil, ErrUserNotFound
		}
		global.Logger.Error("Failed to find user", zap.Error(err))
		return nil, ErrDatabaseError
	}

	if userInfo.IsDeleted {
		return nil, ErrUserAccountDeleted
	}

	updated := false
	if req.FirstName != nil {
		userInfo.FirstName = *req.FirstName
		updated = true
	}
	if req.LastName != nil {
		userInfo.LastName = *req.LastName
		updated = true
	}
	if req.Gender != nil {
		userInfo.Gender = *req.Gender
		updated = true
	}
	if req.Avatar != nil {
		if strings.TrimSpace(*req.Avatar) != "" {
			avatarURL, err := h.uploadAvatar(ctx, *req.Avatar)
			if err != nil {
				global.Logger.Error("Failed to upload avatar", zap.Error(err))
				return nil, ErrAvatarUploadFailed
			}
			userInfo.Avatar = avatarURL
		} else {
			userInfo.Avatar = ""
		}
		updated = true
	}

	if !updated {
		return userInfo, nil
	}

	userInfo.UpdatedAt = time.Now()

	userUpdateDTO := dtos.UpdateProfileDTO{
		FirstName: &userInfo.FirstName,
		LastName:  &userInfo.LastName,
		Avatar:    &userInfo.Avatar,
		Gender:    &userInfo.Gender,
	}

	err = h.userRepo.Update(ctx, userID, &userUpdateDTO)
	if err != nil {
		global.Logger.Error("Failed to update user", zap.Error(err))
		return nil, ErrDatabaseError
	}

	global.Logger.Info("User profile updated successfully", zap.String("userID", userID))
	return userInfo, nil
}

func (h *userImplHandler) ListUsers(ctx context.Context, page, limit int64) (*vo.UsersPaginationResponse, error) {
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

func (h *userImplHandler) uploadAvatar(ctx context.Context, avatarBase64 string) (string, error) {
	if !strings.HasPrefix(avatarBase64, "data:image/") {
		return "", ErrInvalidImageFormat
	}

	imageDto := model.ImageDto{
		Base64: avatarBase64,
		Key:    uuid.New().String(),
	}

	statusCode, responses, err := r2.R2Service().UploadFileBase64(ctx, "avatars", []model.ImageDto{imageDto})
	if err != nil {
		return "", err
	}

	if statusCode != 200 || len(responses) == 0 {
		return "", ErrAvatarR2UploadFailed
	}

	return responses[0].Url, nil
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	regex := regexp.MustCompile(pattern)
	return regex.MatchString(email)
}

func (h *userImplHandler) GetAverageWatchTime(ctx context.Context, userID string) (*dtos.AverageWatchTimeResponse, error) {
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
