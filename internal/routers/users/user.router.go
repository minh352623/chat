package users

import (
	"ecom/internal/controller/users"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type UserRouter struct{}

func (ur *UserRouter) InitUserRouter(Router *gin.RouterGroup) {
	userRouter := Router.Group("users")
	{
		basicAuth := userRouter.Group("")
		basicAuth.Use(middlewares.BasicAuthMiddleware())
		{
			basicAuth.POST("/register", users.User.Register)
			basicAuth.POST("/login", users.Account.Login)

			basicAuth.POST("/account/refresh", users.Account.RefreshToken)
			basicAuth.GET("/account/validate", users.Account.ValidateToken)
			basicAuth.POST("/account/logout", users.Account.Logout)
		}
	}
}
