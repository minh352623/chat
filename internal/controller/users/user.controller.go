package users

import (
	"ecom/internal/model"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/internal/service/user/impl"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

var User = new(UserController)

// Register godoc
// @Summary Register a new user
// @Description Create a new user account with validation
// @Tags User - Account
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param request body dtos.RegisterDTO true "Registration request"
// @Success 201 {object} response.ResponseData{data=dtos.UserBaseInfo}
// @Failure 400 {object} response.ResponseData
// @Failure 409 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var req dtos.RegisterDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Validation failed")
		return
	}

	//_, _, err := application.ApplicationInfo().GetApplicationByKey(c.Request.Context(), req.Provider)
	//if err != nil {
	//	response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get application info")
	//	return
	//}

	createResp, err := user.UserHandler().Register(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, impl.ErrUsernameAlreadyExists) || errors.Is(err, impl.ErrEmailAlreadyExists) {
			response.ErrorResponse(c, http.StatusConflict, "User already exists")
			return
		}
		if errors.Is(err, impl.ErrInvalidEmailFormat) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid email")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	response.SuccessResponse(c, http.StatusCreated, createResp)
}

// GetUserProfile godoc
// @Summary Get user profile
// @Description Get the authenticated user's profile information
// @Tags User - Account
// @Accept json
// @Produce json
// @Security bearerToken
// @Param Authorization header string true "Access token"
// @Success 200 {object} response.ResponseData{data=dtos.UserBaseInfo}
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/me/profile [get]
func (uc *UserController) GetUserProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	profile, err := user.UserHandler().GetUserProfile(c.Request.Context(), userID.(string))
	if err != nil {
		if errors.Is(err, impl.ErrUserNotFound) || errors.Is(err, impl.ErrUserAccountDeleted) {
			response.ErrorResponse(c, http.StatusNotFound, "User not found")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user profile")
		return
	}

	response.SuccessResponse(c, http.StatusOK, profile)
}

// ListUsers godoc
// @Summary Get list of users with pagination
// @Description Get a paginated list of all users
// @Tags User - Dashboard
// @Accept json
// @Produce json
// @Security bearerToken
// @Param Authorization header string true "Access token"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 10)"
// @Success 200 {object} response.ResponseData{data=model.PaginationRequest}
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/dashboard [get]
func (uc *UserController) ListUsers(c *gin.Context) {
	_, err := auth.BindInternalUser(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	var pagination model.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid query parameters")
		return
	}

	page := int64(1)
	if pagination.Page != nil {
		page = *pagination.Page
	}
	limit := int64(10)
	if pagination.Limit != nil {
		limit = *pagination.Limit
	}

	res, err := user.UserHandler().ListUsers(c.Request.Context(), page, limit)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user list")
		return
	}

	response.SuccessResponse(c, http.StatusOK, res)
}

// UpdateUserProfile godoc
// @Summary Update user profile
// @Description Update the authenticated user's profile information
// @Tags User - Account
// @Accept json
// @Produce json
// @Security bearerToken
// @Param Authorization header string true "Access token"
// @Param request body dtos.UpdateProfileDTO true "Profile update request"
// @Success 200 {object} response.ResponseData{data=dtos.UserBaseInfo}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/me/profile [put]
func (uc *UserController) UpdateUserProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req dtos.UpdateProfileDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	profile, err := user.UserHandler().UpdateUserProfile(c.Request.Context(), userID.(string), &req)
	if err != nil {
		if errors.Is(err, impl.ErrUserNotFound) || errors.Is(err, impl.ErrUserAccountDeleted) {
			response.ErrorResponse(c, http.StatusNotFound, "User not found")
			return
		}
		if errors.Is(err, impl.ErrAvatarUploadFailed) {
			response.ErrorResponse(c, http.StatusBadRequest, "Failed to upload avatar")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user profile")
		return
	}

	response.SuccessResponse(c, http.StatusOK, profile)
}

// GetAverageWatchTime godoc
// @Summary Get average watch time for user
// @Description Get the average watch time for a specific user from video tracking service
// @Tags User - Analytics
// @Accept json
// @Produce json
// @Security bearerToken
// @Success 200 {object} response.ResponseData{data=dtos.AverageWatchTimeResponse}
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/average-watch-time [get]
func (uc *UserController) GetAverageWatchTime(c *gin.Context) {
	userInfo, err := auth.BindUserInfo(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "User ID is required")
		return
	}

	result, err := user.UserHandler().GetAverageWatchTime(c.Request.Context(), userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get average watch time")
		return
	}

	response.SuccessResponse(c, http.StatusOK, result)
}
