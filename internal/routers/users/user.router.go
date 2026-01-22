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
		public := userRouter.Group("")
		{
			public.POST("/register", users.User.Register)
		}

		protected := userRouter.Group("")
		protected.Use(middlewares.BasicAuthMiddleware())
		{
			// protected.GET("/profile", users.User.GetProfile)
			// protected.PUT("/profile", users.User.UpdateProfile)
		}
	}
}
