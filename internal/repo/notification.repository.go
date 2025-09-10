package repo

import (
	"context"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	notificationCollection     = "notification"
	userNotificationCollection = "user_notification"
)

type INotificationRepository interface {
	CreateNotification(data *types.CreateNotificationDto) (*types.NotificationDto, error)
}

type notificationRepository struct {
	db *mongo.Database
}

func NewNotificationRepository(db *mongo.Database) INotificationRepository {
	return &notificationRepository{db: db}
}

func (n notificationRepository) CreateNotification(data *types.CreateNotificationDto) (*types.NotificationDto, error) {
	var (
		args             types.NotificationDto
		userNotification types.CreateUserNotificationDto
	)
	id := bson.NewObjectID()

	args = types.NotificationDto{
		ID:          id,
		Title:       data.Title,
		PostID:      data.PostID,
		CommentID:   data.CommentID,
		Type:        data.Type,
		Category:    data.Category,
		Message:     data.Message,
		ScheduledAt: data.ScheduledAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	userNotification = types.CreateUserNotificationDto{
		ID:             bson.NewObjectID(),
		UserID:         data.Recipient,
		NotificationID: args.ID,
		IsRead:         false,
		Status:         types.UserNotificationStatusProcessing,
		CreatedAt:      args.CreatedAt,
		UpdatedAt:      args.UpdatedAt,
	}

	_, err := n.db.Collection(notificationCollection).InsertOne(context.Background(), args)

	if err != nil {
		return nil, err
	}

	_, err = n.db.Collection(userNotificationCollection).InsertOne(context.Background(), userNotification)

	if err != nil {
		return nil, err
	}

	saveNotification := types.CreateNotificationDto{
		Category:  types.NotificationCategoryPostComment,
		Type:      types.NotificationTypeAlert,
		Recipient: data.Recipient,
		SenderID:  data.SenderID,
		PostID:    data.PostID,
		CommentID: data.CommentID,
		Message:   data.Message,
		Data:      data.Data,
	}

	_, err = notification.NotificationHandler().DashboardSendNotification(context.Background(), &saveNotification)

	if err != nil {
		_, err = n.db.Collection(userNotificationCollection).UpdateOne(context.Background(), bson.M{"_id": userNotification.ID}, bson.M{"$set": bson.M{"status": types.UserNotificationStatusFailed}})
		if err != nil {
			return nil, err
		}
	}

	_, err = n.db.Collection(userNotificationCollection).UpdateOne(context.Background(), bson.M{"_id": userNotification.ID}, bson.M{"$set": bson.M{"status": types.UserNotificationStatusSent}})

	if err != nil {
		return nil, err
	}

	return &args, nil
}
