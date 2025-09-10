package users

import (
	"ecom/internal/controller/users"

	"github.com/gin-gonic/gin"
)

type UserRouter struct{}

func (ur *UserRouter) InitUserRouter(Router *gin.RouterGroup) {
	userRouter := Router.Group("users")
	{
		userRouter.POST("/channel-events", users.User.CheckChannelEvent)
		userRouter.GET("/combo-filter", users.User.GetComboFilter)
		userRouter.POST("/combo-filter", users.User.GetUserFromComboFilter)
	}
}
