package notification

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
	"ecom/internal/vo"
)

type (
	INotificationHandler interface {
		SendNotification(channel string, data types.NotificationData) error
		SendDataToSocket(data map[string]interface{}) error
		DashboardSendNotification(data model.DashboardNotificationDto) error
		GetListUserOnline(ctx context.Context, channel string) (types.UsersOnlineRes, error)
	}

	INotificationService interface {
		GetUserNotifications(ctx context.Context, userID string, req vo.ListNotificationReq) (*model.NotificationListResponse, error)
		MarkNotificationAsRead(ctx context.Context, userID, notificationID string) error
		MarkAllNotificationsAsRead(ctx context.Context, userID string) error
		CreatePostNotification(ctx context.Context, post *model.Post, participants []string) error
	}
)

var (
	localNotificationHandler INotificationHandler
	localNotificationService INotificationService
)

func NotificationHandler() INotificationHandler {
	if localNotificationHandler == nil {
		panic("NotificationHandler not initialized")
	}
	return localNotificationHandler
}

func NotificationService() INotificationService {
	if localNotificationService == nil {
		panic("NotificationService not initialized")
	}
	return localNotificationService
}

func InitNotificationService(notificationService INotificationService) {
	localNotificationService = notificationService
}

func InitNotificationHandler(notificationHandler INotificationHandler) {
	localNotificationHandler = notificationHandler
}
