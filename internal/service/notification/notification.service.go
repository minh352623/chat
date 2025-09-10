package notification

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
)

type (
	INotificationHandler interface {
		SendNotification(channel string, data types.NotificationData) error
		SendDataToSocket(data map[string]interface{}) error
		DashboardSendNotificationV2(ctx context.Context, data *types.CreateNotificationDto) (int, error)
		DashboardSendNotification(data model.DashboardNotificationDto) error
		GetListUserOnline(ctx context.Context, channel string) (types.UsersOnlineRes, error)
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
