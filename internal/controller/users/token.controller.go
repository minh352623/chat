package users

import (
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AccountController struct {
}

var Account = new(AccountController)

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags User - Authentication
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param request body dtos.LoginRequestDTO true "Login request"
// @Success 200 {object} response.ResponseData{data=dtos.TokenResponseDTO}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/login [post]
func (ac *AccountController) Login(c *gin.Context) {
	var req dtos.LoginRequestDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(req.Username) == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Username is required")
		return
	}
	if strings.TrimSpace(req.Password) == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Password is required")
		return
	}

	tokenResp, err := user.AccountHandler().RequestAccessToken(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "invalid credentials" || err.Error() == "user account is deleted" {
			response.ErrorResponse(c, http.StatusUnauthorized, "Authentication failed")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to authenticate")
		return
	}

	response.SuccessResponse(c, http.StatusOK, tokenResp)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Refresh JWT access token using refresh token
// @Tags User - Authentication
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param request body dtos.RefreshTokenRequestDTO true "Refresh token request"
// @Success 200 {object} response.ResponseData{data=dtos.TokenResponseDTO}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/tokens/refresh [post]
func (ac *AccountController) RefreshToken(c *gin.Context) {
	var req dtos.RefreshTokenRequestDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(req.RefreshToken) == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Refresh token is required")
		return
	}

	tokenResp, err := user.AccountHandler().RefreshAccessToken(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "invalid refresh token" || err.Error() == "refresh token is revoked" {
			response.ErrorResponse(c, http.StatusUnauthorized, "Invalid refresh token")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to refresh token")
		return
	}

	response.SuccessResponse(c, http.StatusOK, tokenResp)
}

// ValidateToken godoc
// @Summary Validate access token
// @Description Validate JWT access token
// @Tags User - Authentication
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param token query string true "Access token"
// @Success 200 {object} response.ResponseData{data=dtos.TokenValidationDTO}
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/tokens/validate [get]
func (ac *AccountController) ValidateToken(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if strings.TrimSpace(token) == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Token is required")
		return
	}

	validationResp, err := user.AccountHandler().ValidateAccessToken(c.Request.Context(), token)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to validate token")
		return
	}

	response.SuccessResponse(c, http.StatusOK, validationResp)
}

// Logout godoc
// @Summary User logout
// @Description Logout user and invalidate access token
// @Tags User - Authentication
// @Accept json
// @Produce json
// @Security bearerToken
// @Param Authorization header string true "Access token"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /users/tokens/logout [post]
func (ac *AccountController) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Authorization header is required")
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if strings.TrimSpace(token) == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Access token is required")
		return
	}

	err := user.AccountHandler().Logout(c.Request.Context(), token)
	if err != nil {
		if err.Error() == "invalid token" {
			response.ErrorResponse(c, http.StatusUnauthorized, "Invalid token")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to logout")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Logout successful")
}
