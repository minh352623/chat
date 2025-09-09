package notification

import (
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
)

type (
	INotificationHandler interface {
		SendNotification(channel string, data types.NotificationData) error
		SendDataToSocket(data map[string]interface{}) error
		DashboardSendNotification(data model.DashboardNotificationDto) error
	}
)

var (
	localNotificationHandler INotificationHandler
)

func NotificationHandler() INotificationHandler {
	if localNotificationHandler == nil {
		panic("NotificationHandler not initialized")
	}
	return localNotificationHandler
}

func InitNotificationHandler(notificationHandler INotificationHandler) {
	localNotificationHandler = notificationHandler
}
