package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/post"
	consts "ecom/pkg/const"
	"fmt"
	"slices"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type postNotificationImpl struct {
	postRepo repo.IPostRepository
}

func NewPostNotificationImpl(postRepo repo.IPostRepository) post.IPostNotificationService {
	return &postNotificationImpl{
		postRepo: postRepo,
	}
}

func (p *postNotificationImpl) SendPostNotifications(ctx context.Context, post *model.Post, key string, notificationID string) error {
	participants, err := p.GetPostParticipants(ctx, post, key)
	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	// Filter out the post owner from participants
	filteredParticipants := make([]string, 0)
	for _, participant := range participants {
		if participant != post.OwnerID {
			filteredParticipants = append(filteredParticipants, participant)
		}
	}

	if len(filteredParticipants) == 0 {
		global.Logger.Info("No participants to notify")
		return nil
	}

	// Get online users to determine delivery method
	dataOnline, errOnline := notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)
	if errOnline != nil {
		global.Logger.Error("Failed to get online users", zap.Error(errOnline))
		return errOnline
	}

	batchSize := 100
	if (len(filteredParticipants) / batchSize) > 100 {
		batchSize = 100
	} else {
		batchSize = len(filteredParticipants)
	}
	totalParticipants := len(filteredParticipants)
	totalBatches := (totalParticipants + batchSize - 1) / batchSize

	var wg sync.WaitGroup

	for batch := range totalBatches {
		batchParticipants := filteredParticipants[batch*batchSize : min((batch+1)*batchSize, totalParticipants)]

		wg.Add(len(batchParticipants))
		for _, participant := range batchParticipants {
			go func(participantID string) {
				defer wg.Done()
				p.sendNotificationToParticipant(ctx, post, participantID, dataOnline.Users, notificationID)
			}(participant)
		}
		wg.Wait()
	}

	global.Logger.Info("Post notifications sent successfully", zap.Int("recipients", len(filteredParticipants)))
	return nil
}

func (p *postNotificationImpl) sendNotificationToParticipant(ctx context.Context, post *model.Post, participantID string, onlineUsers []string, notificationID string) {
	_, err := uuid.Parse(participantID)
	if err == nil {
		notificationPayload := p.BuildPostNotificationPayload(post, participantID)

		if slices.Contains(onlineUsers, participantID) {
			isRead := false
			post.NotificationID = &notificationID
			post.IsRead = &isRead
			// User is online - send real-time WebSocket notification
			err := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "user:" + participantID,
				"data": map[string]interface{}{
					"transaction_type": consts.TransactionTypePostNotification,
					"detail":           post,
					"post_id":          post.ID.Hex(),
					"post_title":       post.Title,
					"post_type":        post.Type,
					"message":          p.buildNotificationMessage(post),
					"success":          true,
				},
			})
			if err != nil {
				global.Logger.Error("Failed to send WebSocket notification",
					zap.Error(err),
					zap.String("participant_id", participantID),
					zap.String("post_id", post.ID.Hex()))
			}
		} else {
			// User is offline - send push notification
			// err := notification.NotificationHandler().SendNotification(notificationPayload)
			_, err := notification.NotificationHandler().SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
				SubscriberIDs: []uuid.UUID{uuid.MustParse(notificationPayload.ChannelName)},
				Title:         notificationPayload.Title,
				Body:          notificationPayload.Message.Message,
			})
			if err != nil {
				global.Logger.Error("Failed to send push notification",
					zap.Error(err),
					zap.String("participant_id", participantID),
					zap.String("post_id", post.ID.Hex()))
			}
		}
	}
}

func (p *postNotificationImpl) GetPostParticipants(ctx context.Context, post *model.Post, key string) ([]string, error) {
	participants := make([]string, 0)
	participantSet := make(map[string]bool)

	if post.Participants != nil {
		for _, participant := range post.Participants {
			if participant != "" && !participantSet[participant] {
				participants = append(participants, participant)
				participantSet[participant] = true
			}
		}
	}

	switch post.Type {
	case model.PostAlertType, model.PostDangerType:
		break
	case model.PostWarningType:
		break
	default:
		break
	}

	return participants, nil
}

func (p *postNotificationImpl) BuildPostNotificationPayload(post *model.Post, recipientID string) types.NotificationData {
	var eventName string
	var title string
	var message string

	switch post.Type {
	case model.PostAlertType:
		eventName = "new_alert"
		title = "New Alert"
		message = fmt.Sprintf("Alert: %s", post.Title)
	case model.PostWarningType:
		eventName = "new_warning"
		title = "New Warning"
		message = fmt.Sprintf("Warning: %s", post.Title)
	case model.PostDangerType:
		eventName = "new_danger"
		title = "Critical Notice"
		message = fmt.Sprintf("Critical: %s", post.Title)
	default:
		eventName = "new_post"
		title = "New Post"
		message = fmt.Sprintf("New post: %s", post.Title)
	}

	return types.NotificationData{
		ChannelName: recipientID,
		EventName:   eventName,
		Title:       title,
		Message: types.SendNotificationMessage{
			Data: map[string]interface{}{
				"post_id":      post.ID.Hex(),
				"post_title":   post.Title,
				"post_type":    post.Type,
				"owner_id":     post.OwnerID,
				"content":      post.Content,
				"description":  post.Content,
				"tags":         post.Tags,
				"status":       post.Status,
				"scheduled_at": post.ScheduledAt,
				"created_at":   post.CreatedAt,
			},
			Message: message,
		},
	}
}

func (p *postNotificationImpl) buildNotificationMessage(post *model.Post) string {
	switch post.Type {
	case model.PostAlertType:
		return fmt.Sprintf("Alert: %s", post.Title)
	case model.PostWarningType:
		return fmt.Sprintf("Warning: %s", post.Title)
	case model.PostDangerType:
		return fmt.Sprintf("Critical: %s", post.Title)
	default:
		return fmt.Sprintf("New post: %s", post.Title)
	}
}
