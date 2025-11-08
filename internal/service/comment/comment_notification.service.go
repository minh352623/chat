package comment

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
)

// ICommentNotificationService defines the interface for comment notification operations
type ICommentNotificationService interface {
	// SendCommentNotifications handles notification delivery for new comments
	SendCommentNotifications(ctx context.Context, comment *model.CommentReply, post *model.Post, key string) error

	// GetPostParticipants retrieves all participants involved in a post (author and commenters)
	GetPostParticipants(ctx context.Context, postID string, userID string, key string) ([]string, error)

	// BuildCommentNotificationPayload creates structured notification data for comments
	BuildCommentNotificationPayload(comment *model.CommentReply, post *model.Post, recipientID string) types.NotificationData
}

var localCommentNotificationService ICommentNotificationService

func InitCommentNotificationService(commentNotificationService ICommentNotificationService) {
	localCommentNotificationService = commentNotificationService
}

func CommentNotificationService() ICommentNotificationService {
	return localCommentNotificationService
}
