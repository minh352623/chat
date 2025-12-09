package notification

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
	"ecom/internal/vo"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	INotificationHandler interface {
		SendNotification(data types.NotificationData) error
		SendDataToSocket(data map[string]interface{}) error
		DashboardSendNotification(data model.DashboardNotificationDto) error
		GetListUserOnline(ctx context.Context, channel string, isCache bool) (types.UsersOnlineRes, error)
		GetNotificationByPostID(ctx context.Context, postID bson.ObjectID) (model.Notification, error)
		SendNotificationToUserDevices(dto *types.FcmSendNotificationToUserDevicesDto) (int, error)
	}

	INotificationService interface {
		GetUserNotifications(ctx context.Context, userID string, req vo.ListNotificationReq) (*model.NotificationListResponse, error)
		MarkNotificationAsRead(ctx context.Context, userID, notificationID string) (*int64, error)
		MarkAllNotificationsAsRead(ctx context.Context, userID string) error
		MarkAllCommentNotificationsAsRead(ctx context.Context, userID string, commentID string, roleSlug string) (*int64, error)
		CreatePostNotification(ctx context.Context, post *model.Post, participants []string, scheduledAt *time.Time) (string, error)
		CreateCommentNotification(ctx context.Context, comment *model.Comment, participants []string) error
		CreateReelNotification(ctx context.Context, notificationID int, participants []string, receiverID int, senderID int, reelID string) error
		CreateReelApproveNotification(ctx context.Context, notificationID string, participants []string, receiverID int, senderID int, reelID string) error
		CountNotifications(ctx context.Context, userID string, status model.NotificationStatus) (int, error)
		GetReelCommentNotificationByCommentID(ctx context.Context, commentID int) (*model.ReelNotification, error)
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
