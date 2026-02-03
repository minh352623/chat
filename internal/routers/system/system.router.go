package system

import (
	"ecom/internal/controller/permissions"
	"ecom/internal/controller/roles"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type SystemRouter struct{}

func (s *SystemRouter) InitSystemRouter(Router *gin.RouterGroup) {
	system := Router.Group("system")
	system.Use(middlewares.JWTAuth())
	// system.Use(middlewares.RequirePermission("system.manage"))
	{
		// Permissions
		system.GET("/permissions", permissions.Permission.GetPermissions)
		system.POST("/permissions", permissions.Permission.CreatePermission)
		system.PUT("/permissions/:id", permissions.Permission.UpdatePermission)
		system.DELETE("/permissions/:id", permissions.Permission.DeletePermission)

		// Roles
		system.GET("/roles", roles.Role.GetRoles)
		system.POST("/roles", roles.Role.CreateRole)
		system.PUT("/roles/:id", roles.Role.UpdateRole)
		system.DELETE("/roles/:id", roles.Role.DeleteRole)

		// User Roles
		system.GET("/users/:id/roles", roles.Role.GetUserRoles)
		system.POST("/users/:id/roles", roles.Role.AssignRole)
		system.DELETE("/users/:id/roles/:role_id", roles.Role.RevokeRole)
	}
}
