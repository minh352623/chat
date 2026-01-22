package users

import (
	"ecom/internal/service/application"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

var User = new(UserController)

// Register godoc
// @Summary Register a new user
// @Description Create a new user account with validation
// @Tags users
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

	_, _, err := application.ApplicationInfo().GetApplicationByKey(c.Request.Context(), req.Provider)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get application info")
		return
	}

	createResp, err := user.UserHandler().Register(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "username already exists" || err.Error() == "email already exists" {
			response.ErrorResponse(c, http.StatusConflict, "User already exists")
			return
		}
		if err.Error() == "invalid email format" {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid email")
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	response.SuccessResponse(c, http.StatusCreated, createResp)
}
