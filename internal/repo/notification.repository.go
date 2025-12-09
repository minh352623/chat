package repo

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	notificationsCollection     = "notifications"
	userNotificationsCollection = "user_notifications"
)

type INotificationRepository interface {
	CreateNotification(ctx context.Context, notification *model.Notification) error
	CreateUserNotifications(ctx context.Context, userNotifications []model.UserNotification) error
	GetUserNotifications(ctx context.Context, userID string, req vo.ListNotificationReq) ([]model.NotificationResponse, int64, error)
	MarkNotificationAsRead(ctx context.Context, userID, notificationID string) (*int64, error)
	MarkAllNotificationsAsRead(ctx context.Context, userID string) error
	MarkAllCommentNotificationsAsRead(ctx context.Context, userID string, commentID string, roleSlug string) (*int64, error)
	CountUserNotifications(ctx context.Context, userID string, status model.NotificationStatus) (int, error)
	GetReelCommentNotificationByCommentID(ctx context.Context, commentID int) (*model.ReelNotification, error)
	CreateReelCommentNotification(ctx context.Context, comment *model.ReelNotification) error
	CreateReelCommentNotifications(ctx context.Context, comments []model.ReelNotification) error
	CreateReelApproveNotifications(ctx context.Context, reelApprove []model.ReelApproveNotification) error
}

type notificationRepositoryImpl struct{ db *mongo.Database }

func (r *notificationRepositoryImpl) CountUserNotifications(ctx context.Context, userID string, status model.NotificationStatus) (int, error) {
	count, err := r.db.Collection(userNotificationsCollection).CountDocuments(ctx, bson.M{"user_id": userID, "status": status})
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func NewNotificationRepositoryImpl(db *mongo.Database) INotificationRepository {
	return &notificationRepositoryImpl{db: db}
}

func (r *notificationRepositoryImpl) CreateNotification(ctx context.Context, notification *model.Notification) error {
	fmt.Println(notification.ID, "NewNotification")
	_, err := r.db.Collection(notificationsCollection).InsertOne(ctx, notification)
	return err
}

func (r *notificationRepositoryImpl) CreateUserNotifications(ctx context.Context, userNotifications []model.UserNotification) error {
	if len(userNotifications) == 0 {
		return nil
	}

	docs := make([]interface{}, len(userNotifications))
	for i, un := range userNotifications {
		docs[i] = un
	}

	_, err := r.db.Collection(userNotificationsCollection).InsertMany(ctx, docs)
	return err
}

func (r *notificationRepositoryImpl) CreateReelCommentNotification(ctx context.Context, comment *model.ReelNotification) error {
	_, err := r.db.Collection(userNotificationsCollection).InsertOne(ctx, comment)
	return err
}

func (r *notificationRepositoryImpl) CreateReelApproveNotifications(ctx context.Context, reelApprove []model.ReelApproveNotification) error {
	if len(reelApprove) == 0 {
		return nil
	}

	docs := make([]interface{}, len(reelApprove))
	for i, reelApprove := range reelApprove {
		docs[i] = reelApprove
	}

	_, err := r.db.Collection(userNotificationsCollection).InsertMany(ctx, docs)
	return err
}

func (r *notificationRepositoryImpl) CreateReelCommentNotifications(ctx context.Context, comments []model.ReelNotification) error {
	if len(comments) == 0 {
		return nil
	}

	docs := make([]interface{}, len(comments))
	for i, comment := range comments {
		docs[i] = comment
	}

	_, err := r.db.Collection(userNotificationsCollection).InsertMany(ctx, docs)
	return err
}

func (r *notificationRepositoryImpl) GetUserNotifications(ctx context.Context, userID string, req vo.ListNotificationReq) ([]model.NotificationResponse, int64, error) {
	var statusFilter []model.NotificationStatus
	if len(req.Status) > 0 {
		statusFilter = req.Status
	} else {
		statusFilter = []model.NotificationStatus{model.NotificationStatusUnread, model.NotificationStatusRead}
	}
	// Build the pipeline for aggregation
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "user_id", Value: userID}}}},
		{{Key: "$match", Value: bson.D{{Key: "status", Value: bson.M{"$in": statusFilter}}}}},
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "notifications"},
			{Key: "localField", Value: "notification_id"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "notification"},
		}}},
		{{Key: "$unwind", Value: "$notification"}},
		{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}},
	}

	// Count total documents
	countPipeline := append(pipeline, bson.D{{Key: "$count", Value: "total"}})
	countCursor, err := r.db.Collection(userNotificationsCollection).Aggregate(ctx, countPipeline)
	if err != nil {
		return nil, 0, err
	}
	defer countCursor.Close(ctx)

	var countResult []bson.M
	if err := countCursor.All(ctx, &countResult); err != nil {
		return nil, 0, err
	}

	var totalCount int64
	if len(countResult) > 0 {
		totalCount = int64(countResult[0]["total"].(int32))
	}

	// Add pagination to the main pipeline
	skip := (req.Page - 1) * req.Limit
	pipeline = append(pipeline,
		bson.D{{Key: "$skip", Value: skip}},
		bson.D{{Key: "$limit", Value: req.Limit}},
	)

	cursor, err := r.db.Collection(userNotificationsCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var results []model.NotificationResponse
	for cursor.Next(ctx) {
		var result struct {
			ID             bson.ObjectID            `bson:"_id" json:"id"`
			Status         model.NotificationStatus `bson:"status" json:"status"`
			ReadAt         *time.Time               `bson:"read_at" json:"read_at"`
			CreatedAt      time.Time                `bson:"created_at" json:"created_at"`
			NotificationID bson.ObjectID            `bson:"notification_id" json:"notification_id"`
			Notification   struct {
				ID        bson.ObjectID `bson:"_id" json:"id"`
				PostID    bson.ObjectID `bson:"post_id" json:"post_id"`
				Title     string        `bson:"title" json:"title"`
				Content   string        `bson:"content" json:"content"`
				Type      string        `bson:"type" json:"type"`
				CreatedBy string        `bson:"created_by" json:"created_by"`
			} `bson:"notification" json:"notification"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, 0, err
		}

		fmt.Println(result.ID.Hex(), result.Status, result.Notification.ID)

		results = append(results, model.NotificationResponse{
			ID:             result.ID.Hex(),
			NotificationID: result.NotificationID.Hex(),
			PostID:         result.Notification.PostID.Hex(),
			Title:          result.Notification.Title,
			Content:        result.Notification.Content,
			Type:           result.Notification.Type,
			CreatedBy:      result.Notification.CreatedBy,
			Status:         string(result.Status),
			ReadAt:         result.ReadAt,
			CreatedAt:      result.CreatedAt,
		})
	}

	return results, totalCount, cursor.Err()
}

func (r *notificationRepositoryImpl) MarkNotificationAsRead(ctx context.Context, userID, notificationID string) (*int64, error) {
	notificationObjectID, err := bson.ObjectIDFromHex(notificationID)
	if err != nil {
		return nil, errors.New("invalid notification ID")
	}

	filter := bson.D{
		{Key: "user_id", Value: userID},
		{Key: "notification_id", Value: notificationObjectID},
	}

	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.NotificationStatusRead},
			{Key: "read_at", Value: time.Now()},
			{Key: "updated_at", Value: time.Now()},
		}},
	}

	result, err := r.db.Collection(userNotificationsCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, err
	}

	if result.MatchedCount == 0 {
		return nil, errors.New("notification not found")
	}

	return &result.MatchedCount, nil
}

func (r *notificationRepositoryImpl) MarkAllNotificationsAsRead(ctx context.Context, userID string) error {
	filter := bson.D{
		{Key: "user_id", Value: userID},
		{Key: "status", Value: model.NotificationStatusUnread},
	}

	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.NotificationStatusRead},
			{Key: "read_at", Value: time.Now()},
			{Key: "updated_at", Value: time.Now()},
		}},
	}

	_, err := r.db.Collection(userNotificationsCollection).UpdateMany(ctx, filter, update)
	return err
}

func (r *notificationRepositoryImpl) MarkAllCommentNotificationsAsRead(ctx context.Context, userID string, commentID string, roleSlug string) (*int64, error) {
	var fromCommentNotification model.UserNotification
	parseID, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return nil, err
	}
	err = r.db.Collection(userNotificationsCollection).FindOne(ctx, bson.M{"notification_id": parseID}).Decode(&fromCommentNotification)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"$or": []bson.M{
			bson.M{
				"$and": []bson.M{
					bson.M{"status": model.NotificationStatusUnread},
					bson.M{"created_at": bson.M{"$gte": bson.NewDateTimeFromTime(fromCommentNotification.CreatedAt)}},
				},
				"$or": []bson.M{
					bson.M{"user_id": userID},
					bson.M{"user_id": roleSlug},
				},
			},
		},
	}

	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.NotificationStatusRead},
			{Key: "updated_at", Value: time.Now()},
		}},
	}

	result, err := r.db.Collection(userNotificationsCollection).UpdateMany(ctx, filter, update)

	if err != nil {
		return nil, err
	}

	return &result.MatchedCount, err
}

func (r *notificationRepositoryImpl) GetReelCommentNotificationByCommentID(ctx context.Context, commentID int) (*model.ReelNotification, error) {
	var commentNotification model.ReelNotification
	err := r.db.Collection(userNotificationsCollection).FindOne(ctx, bson.M{"notification_id": commentID}).Decode(&commentNotification)
	if err != nil {
		return nil, err
	}
	return &commentNotification, nil
}
