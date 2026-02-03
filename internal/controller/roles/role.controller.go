package roles

import (
	"ecom/internal/model"
	"ecom/internal/service/roles"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var Role = new(RoleController)

type RoleController struct{}

func NewRoleController() *RoleController {
	return &RoleController{}
}

// GetRoles godoc
// @Summary List roles
// @Description Get roles with cursor-based pagination
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.CursorParams false "Pagination parameters"
// @Success 200 {object} model.RoleCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/roles [get]
func (c *RoleController) GetRoles(ctx *gin.Context) {
	var params model.CursorParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	result, err := roles.RoleService().GetRolesWithCursor(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// CreateRole godoc
// @Summary Create role
// @Description Create a new role
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreateRoleRequest true "Create Role Request"
// @Success 201 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/roles [post]
func (c *RoleController) CreateRole(ctx *gin.Context) {
	var req model.CreateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := roles.RoleService().CreateRole(ctx, req); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, nil)
}

// UpdateRole godoc
// @Summary Update role
// @Description Update an existing role
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Role ID"
// @Param body body model.UpdateRoleRequest true "Update Role Request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/roles/{id} [put]
func (c *RoleController) UpdateRole(ctx *gin.Context) {
	id := ctx.Param("id")
	var req model.UpdateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := roles.RoleService().UpdateRole(ctx, id, req); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// DeleteRole godoc
// @Summary Delete role
// @Description Delete an existing role
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Role ID"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/roles/{id} [delete]
func (c *RoleController) DeleteRole(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := roles.RoleService().DeleteRole(ctx, id); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// AssignRole godoc
// @Summary Assign role to user
// @Description Assign a role to a user
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "User ID"
// @Param body body object{role_id=string} true "Assign Role Request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/users/{id}/roles [post]
func (c *RoleController) AssignRole(ctx *gin.Context) {
	// POST /users/:id/roles
	userID := ctx.Param("id")
	var req struct {
		RoleID string `json:"role_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := roles.RoleService().AssignRole(ctx, userID, req.RoleID); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// RevokeRole godoc
// @Summary Revoke role from user
// @Description Revoke a role from a user
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "User ID"
// @Param role_id path string true "Role ID"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/users/{id}/roles/{role_id} [delete]
func (c *RoleController) RevokeRole(ctx *gin.Context) {
	// DELETE /users/:id/roles/:role_id
	userID := ctx.Param("id")
	roleID := ctx.Param("role_id")

	if err := roles.RoleService().RevokeRole(ctx, userID, roleID); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// GetUserRoles godoc
// @Summary Get user roles
// @Description Get all roles assigned to a user
// @Tags Dashboard - Roles
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "User ID"
// @Success 200 {object} response.ResponseData{data=[]model.Role}
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/users/{id}/roles [get]
func (c *RoleController) GetUserRoles(ctx *gin.Context) {
	userID := ctx.Param("id")
	result, err := roles.RoleService().GetUserRoles(ctx, userID)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
