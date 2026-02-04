package middlewares

import (
	"context"
	"ecom/global"
	"ecom/internal/repo"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequirePermission creates a middleware that checks if the authenticated user has the required permission
func RequirePermission(requiredPerm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInfo, err := auth.BindInternalUser(c)

		if err != nil {
			response.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}

		// Initialize RoleRepository
		roleRepo := repo.NewRoleRepository(global.MongoDB.Database(global.Config.MongoDB.DBName))

		// 1. Get User Roles
		userRoles, err := roleRepo.FindUserRoles(context.Background(), userInfo.Sub.String())
		if err != nil {
			global.Logger.Error("Failed to fetch user roles", zap.Error(err))
			response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error")
			c.Abort()
			return
		}

		if len(userRoles) == 0 {
			response.ErrorResponse(c, http.StatusForbidden, "Forbidden: No roles assigned")
			c.Abort()
			return
		}

		// 2. Get Roles details to check permissions
		var roleIDs []string
		for _, ur := range userRoles {
			roleIDs = append(roleIDs, ur.RoleID)
		}

		roles, err := roleRepo.GetPermissionsByRoleIDs(context.Background(), roleIDs)
		if err != nil {
			global.Logger.Error("Failed to fetch roles", zap.Error(err))
			response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error")
			c.Abort()
			return
		}

		// 3. Check if any role has the required permission
		hasPermission := false
		for _, role := range roles {
			// Check if role is Super Admin (bypass check) - Optional but common
			if role.Slug == "super_admin" {
				hasPermission = true
				break
			}
			for _, perm := range role.Permissions {
				if perm == requiredPerm {
					hasPermission = true
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			response.ErrorResponse(c, http.StatusForbidden, "Forbidden: Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}
