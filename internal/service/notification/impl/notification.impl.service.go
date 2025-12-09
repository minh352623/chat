package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/notification"
	"ecom/internal/vo"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type notificationServiceImpl struct {
	notificationRepo repo.INotificationRepository
	commentRepo      repo.ICommentRepository
}

func (s *notificationServiceImpl) CountNotifications(ctx context.Context, userID string, status model.NotificationStatus) (int, error) {
	return s.notificationRepo.CountUserNotifications(ctx, userID, status)
}

func NewNotificationServiceImpl(notificationRepo repo.INotificationRepository, commentRepo repo.ICommentRepository) notification.INotificationService {
	return &notificationServiceImpl{
		notificationRepo: notificationRepo,
		commentRepo:      commentRepo,
	}
}

func (s *notificationServiceImpl) CreateReelApproveNotification(ctx context.Context, notificationID string, participants []string, receiverID int, senderID int, reelID string) error {
	var userReelNotifications []model.ReelApproveNotification

	for _, participantID := range participants {

		userReelNotifications = append(userReelNotifications, model.ReelApproveNotification{
			ID:                        bson.NewObjectID(),
			UserID:                    participantID,
			Status:                    model.NotificationStatusUnread,
			CreatedAt:                 time.Now(),
			UpdatedAt:                 time.Now(),
			NotificationID:            notificationID,
			PeerTubeReceivedAccountID: receiverID,
			PeerTubeSenderAccountID:   senderID,
			ReelID:                    reelID,
		})
	}

	return s.notificationRepo.CreateReelApproveNotifications(ctx, userReelNotifications)
}

func (s *notificationServiceImpl) CreateReelNotification(ctx context.Context, notificationID int, participants []string, receiverID int, senderID int, reelID string) error {
	var userReelNotifications []model.ReelNotification

	for _, participantID := range participants {

		userReelNotifications = append(userReelNotifications, model.ReelNotification{
			ID:                        bson.NewObjectID(),
			UserID:                    participantID,
			Status:                    model.NotificationStatusUnread,
			CreatedAt:                 time.Now(),
			UpdatedAt:                 time.Now(),
			NotificationID:            notificationID,
			PeerTubeReceivedAccountID: receiverID,
			PeerTubeSenderAccountID:   senderID,
			ReelID:                    reelID,
		})
	}

	return s.notificationRepo.CreateReelCommentNotifications(ctx, userReelNotifications)
}

func (s *notificationServiceImpl) GetReelCommentNotificationByCommentID(ctx context.Context, commentID int) (*model.ReelNotification, error) {
	return s.notificationRepo.GetReelCommentNotificationByCommentID(ctx, commentID)
}

func (s *notificationServiceImpl) CreateCommentNotification(ctx context.Context, comment *model.Comment, participants []string) error {
	userNotifications := make([]model.UserNotification, 0, len(participants))

	for _, participantID := range participants {
		userNotifications = append(userNotifications, model.UserNotification{
			ID:             bson.NewObjectID(),
			NotificationID: comment.ID,
			UserID:         participantID,
			Status:         model.NotificationStatusUnread,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		})
	}

	if len(userNotifications) > 0 {
		return s.notificationRepo.CreateUserNotifications(ctx, userNotifications)
	}

	return nil
}

func (s *notificationServiceImpl) GetUserNotifications(ctx context.Context, userID string, req vo.ListNotificationReq) (*model.NotificationListResponse, error) {
	// Set default values
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}

	notifications, totalCount, err := s.notificationRepo.GetUserNotifications(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return &model.NotificationListResponse{
		Notifications: notifications,
		TotalCount:    totalCount,
		Page:          req.Page,
		PageSize:      req.Limit,
	}, nil
}

func (s *notificationServiceImpl) MarkNotificationAsRead(ctx context.Context, userID, notificationID string) (*int64, error) {
	return s.notificationRepo.MarkNotificationAsRead(ctx, userID, notificationID)
}

func (s *notificationServiceImpl) CountUserNotifications(ctx context.Context, userID string, status model.NotificationStatus) (int, error) {
	return s.notificationRepo.CountUserNotifications(ctx, userID, status)
}

func (s *notificationServiceImpl) MarkAllNotificationsAsRead(ctx context.Context, userID string) error {
	return s.notificationRepo.MarkAllNotificationsAsRead(ctx, userID)
}

func (s *notificationServiceImpl) MarkAllCommentNotificationsAsRead(ctx context.Context, userID string, commentID string, roleSlug string) (*int64, error) {
	return s.notificationRepo.MarkAllCommentNotificationsAsRead(ctx, userID, commentID, roleSlug)
}

func (s *notificationServiceImpl) CreatePostNotification(ctx context.Context, post *model.Post, participants []string, scheduledAt *time.Time) (string, error) {
	// Create the main notificationInfo record
	notificationInfo := &model.Notification{
		ID:        bson.NewObjectID(),
		PostID:    post.ID,
		Title:     post.Title,
		Content:   post.Content,
		Type:      string(post.Type),
		CreatedBy: post.OwnerID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if scheduledAt != nil {
		notificationInfo.Status = model.NotificationSendStatusUnsent
		notificationInfo.ScheduledAt = scheduledAt
	} else {
		notificationInfo.Status = model.NotificationSendStatusSent
	}

	if err := s.notificationRepo.CreateNotification(ctx, notificationInfo); err != nil {
		return "", err
	}

	// Create individual user notificationInfo records for each participant
	userNotifications := make([]model.UserNotification, 0, len(participants))

	if scheduledAt == nil {
		for _, participantID := range participants {
			userNotifications = append(userNotifications, model.UserNotification{
				ID:             bson.NewObjectID(),
				NotificationID: notificationInfo.ID,
				UserID:         participantID,
				Status:         model.NotificationStatusUnread,
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
		}
	}

	fmt.Println(userNotifications, "PostSchedule")

	if len(userNotifications) > 0 {
		err := s.notificationRepo.CreateUserNotifications(ctx, userNotifications)
		if err == nil {
			return notificationInfo.ID.Hex(), nil
		}
	}

	return "", nil
}
