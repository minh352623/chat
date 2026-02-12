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
		}

		jwtBasicAuth := userRouter.Group("tokens")
		jwtBasicAuth.Use(middlewares.BasicAuthMiddleware())
		{
			jwtBasicAuth.POST("/refresh", users.Account.RefreshToken)
			jwtBasicAuth.GET("/validate", users.Account.ValidateToken)
		}

		jwtAuth := userRouter.Group("tokens")
		jwtAuth.Use(middlewares.JWTAuth())
		{
			jwtAuth.POST("/logout", users.Account.Logout)
		}

		userAuth := userRouter.Group("")
		userAuth.Use(middlewares.JWTAuth())
		{
			userAuth.PUT("/me/profile", users.User.UpdateUserProfile)
			userAuth.GET("/me/profile", users.User.GetUserProfile)
		}

		userJwtAuth := userRouter.Group("")
		userJwtAuth.Use(middlewares.JwtAuthMiddleware())
		{
			userJwtAuth.GET("/average-watch-time", users.User.GetAverageWatchTime)
		}

		userDashboard := userRouter.Group("/dashboard")
		userDashboard.Use(middlewares.JWTAuth())
		{
			userDashboard.GET("", users.User.ListUsers)
		}
	}
}
