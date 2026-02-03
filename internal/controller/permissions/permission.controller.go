package permissions

import (
	"ecom/internal/model"
	"ecom/internal/service/permissions"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var Permission = new(PermissionController)

type PermissionController struct{}

func NewPermissionController() *PermissionController {
	return &PermissionController{}
}

// GetPermissions godoc
// @Summary List permissions
// @Description Get permissions with cursor-based pagination
// @Tags Dashboard - Permissions
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.CursorParams false "Pagination parameters"
// @Success 200 {object} model.PermissionCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/permissions [get]
func (c *PermissionController) GetPermissions(ctx *gin.Context) {
	var params model.CursorParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	result, err := permissions.PermissionService().GetPermissionsWithCursor(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// CreatePermission godoc
// @Summary Create permission
// @Description Create a new permission
// @Tags Dashboard - Permissions
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreatePermissionRequest true "Create Permission Request"
// @Success 201 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/permissions [post]
func (c *PermissionController) CreatePermission(ctx *gin.Context) {
	var req model.CreatePermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := permissions.PermissionService().CreatePermission(ctx, req); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, nil)
}

// UpdatePermission godoc
// @Summary Update permission
// @Description Update an existing permission
// @Tags Dashboard - Permissions
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Permission ID"
// @Param body body model.UpdatePermissionRequest true "Update Permission Request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/permissions/{id} [put]
func (c *PermissionController) UpdatePermission(ctx *gin.Context) {
	id := ctx.Param("id")
	var req model.UpdatePermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := permissions.PermissionService().UpdatePermission(ctx, id, req); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// DeletePermission godoc
// @Summary Delete permission
// @Description Delete an existing permission
// @Tags Dashboard - Permissions
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Permission ID"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /system/permissions/{id} [delete]
func (c *PermissionController) DeletePermission(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := permissions.PermissionService().DeletePermission(ctx, id); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}
