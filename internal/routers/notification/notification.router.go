package notification

import (
	"ecom/internal/controller/notification"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type NotificationsRouter struct{}

func (ur *NotificationsRouter) InitNotificationRouter(Router *gin.RouterGroup) {
	notificationRouterBasic := Router.Group("notifications")
	notificationRouterBasic.Use(middlewares.JwtAuthMiddleware())
	{
		notificationRouterBasic.GET("/", notification.Notification.GetUserNotifications)
		notificationRouterBasic.POST("/read", notification.Notification.MarkNotificationAsRead)
		notificationRouterBasic.POST("/read-all", notification.Notification.MarkAllNotificationsAsRead)
		notificationRouterBasic.POST("/read-all", notification.Notification.MarkAllNotificationsAsRead)
		notificationRouterBasic.GET("/count-notifications/:status", notification.Notification.CountNotifications)
	}
}
