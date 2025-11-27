package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/comment"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	post2 "ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"fmt"
	"slices"
	"sync"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type commentNotificationImpl struct {
	commentRepo repo.ICommentRepository
	postRepo    repo.IPostRepository
}

func NewCommentNotificationImpl(commentRepo repo.ICommentRepository, postRepo repo.IPostRepository) comment.ICommentNotificationService {
	return &commentNotificationImpl{
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}

func (c *commentNotificationImpl) SendCommentNotifications(ctx context.Context, comment *model.CommentReply, post *model.Post, key string) error {
	var (
		wg           sync.WaitGroup
		err          error
		participants []string
		owner        *vo.UserDto
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		participants, err = c.GetPostParticipants(ctx, post.ID.Hex(), comment.CommenterID, key)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		owner, err = user.UserService().GetUserByID(ctx, post.OwnerID, key)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	var parentComment *model.Comment
	if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() && comment.ReplyToCommentID != comment.ParentCommentID {
		parentComment, err = c.commentRepo.GetCommentByID(ctx, *comment.ParentCommentID)
	}

	filteredParticipants := make([]string, 0)

	mappedParticipant := make(map[string]bool)
	for _, participant := range participants {
		mappedParticipant[participant] = true
	}

	if comment.ParentCommentID != nil && parentComment != nil {
		if comment.CommenterID != parentComment.CommenterID {
			if post.Type != model.PostReelType {
				parentInfo, err := user.UserService().GetUserByID(ctx, parentComment.CommenterID, key)
				if err == nil {
					if parentInfo.Role.Slug == owner.Role.Slug {
						//filteredParticipants = append(filteredParticipants, owner.Role.Slug)
					} else {
						filteredParticipants = append(filteredParticipants, parentComment.CommenterID)
					}
				} else {
					filteredParticipants = append(filteredParticipants, parentComment.CommenterID)
				}
			} else {
				filteredParticipants = append(filteredParticipants, parentComment.CommenterID)
			}
		}
		if comment.ReplyToCommentID != nil && comment.CommenterID != comment.ReplyToComment.CommenterID && *comment.ReplyToCommentID != parentComment.ID {
			if post.Type != model.PostReelType {
				repliedToCommenterInfo, err := user.UserService().GetUserByID(ctx, comment.ReplyToComment.CommenterID, key)
				if err == nil {
					if repliedToCommenterInfo.Role.Slug == owner.Role.Slug {
						//filteredParticipants = append(filteredParticipants, owner.Role.Slug)
					} else {
						filteredParticipants = append(filteredParticipants, comment.ReplyToComment.CommenterID)
					}
				} else {
					filteredParticipants = append(filteredParticipants, comment.ReplyToComment.CommenterID)
				}
			} else {
				filteredParticipants = append(filteredParticipants, comment.ReplyToComment.CommenterID)
			}
		}
	} else {
		if comment.CommenterID != owner.ID.String() {
			if mappedParticipant[owner.Role.Slug] {
				filteredParticipants = append(filteredParticipants, owner.Role.Slug)
			} else {
				filteredParticipants = append(filteredParticipants, owner.ID.String())
			}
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

	for batch := range totalBatches {
		batchParticipants := filteredParticipants[batch*batchSize : min((batch+1)*batchSize, totalParticipants)]

		wg.Add(len(batchParticipants))
		for _, participant := range batchParticipants {
			go func(p string) {
				defer wg.Done()
				var (
					countUnreadMessage  int64
					oldestUnreadMessage string
					totalComment        int64
					innerWg             sync.WaitGroup
				)
				innerWg.Add(2)
				go func() {
					defer innerWg.Done()
					countUnreadMessage, oldestUnreadMessage, _ = c.commentRepo.CountUnreadComments(ctx, post.ID.Hex(), p, p)
					if countUnreadMessage == 0 {
						countUnreadMessage = 1
						oldestUnreadMessage = comment.ID.Hex()
					} else {
						if oldestUnreadMessage != comment.ID.Hex() {
							countUnreadMessage += 1
						}
					}
				}()
				go func() {
					defer innerWg.Done()
					totalComment, _ = c.postRepo.GetPostTotalComments(ctx, comment.PostID)
				}()
				innerWg.Wait()
				if p == owner.Role.Slug || p == owner.ID.String() {
					if post.Type != model.PostReelType {
						c.sendNotificationByRole(comment, post, p, countUnreadMessage, oldestUnreadMessage, totalComment, owner.RoleID.String())
					} else {
						c.sendNotificationToParticipant(ctx, comment, post, p, dataOnline.Users, &countUnreadMessage, &oldestUnreadMessage)
					}
				} else {
					if post.Type != model.PostReelType {
						c.sendNotificationToParticipant(ctx, comment, post, p, dataOnline.Users, nil, nil)
					} else {
						c.sendNotificationToParticipant(ctx, comment, post, p, dataOnline.Users, &countUnreadMessage, &oldestUnreadMessage)
					}
				}
			}(participant)
		}
		wg.Wait()
	}

	go func() {
		if err := notification.NotificationService().CreateCommentNotification(context.Background(), &model.Comment{
			ID:               comment.ID,
			PostID:           comment.PostID,
			CommenterID:      comment.CommenterID,
			Content:          comment.Content,
			Likes:            comment.Likes,
			ParentCommentID:  comment.ParentCommentID,
			ReplyToCommentID: comment.ReplyToCommentID,
			TimePin:          comment.TimePin,
			CreatedAt:        comment.CreatedAt,
			UpdatedAt:        comment.UpdatedAt,
		}, filteredParticipants); err != nil {
			global.Logger.Error("CreatePostNotification", zap.Error(err))
		}
	}()

	global.Logger.Info("Comment notifications sent successfully", zap.Int("recipients", len(filteredParticipants)))
	return nil
}

func (c *commentNotificationImpl) sendNotificationToParticipant(ctx context.Context, comment *model.CommentReply, post *model.Post, participantID string, onlineUsers []string, countUnreadMessage *int64, oldestUnreadMessage *string) {
	_, err := uuid.Parse(participantID)
	if err == nil {
		notificationPayload := c.BuildCommentNotificationPayload(comment, post, participantID)

		if slices.Contains(onlineUsers, participantID) {
			// User is online - send real-time WebSocket notification
			err := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "user:" + participantID,
				"data": map[string]interface{}{
					"transaction_type": consts.TransactionTypeCommentNotification,
					"detail":           comment,
					"commenter":        comment.Commenter,
					"reply_to_comment": comment.ReplyToComment,
					"replies":          comment.Replies,
					"parent_comment":   comment.ParentCommentID,
					"content":          comment.Content,
					"post_id":          post.ID.Hex(),
					"post_title":       post.Title,
					"message":          fmt.Sprintf("New comment on \"%s\"", post.Title),
					"success":          true,
				},
			})
			if err != nil {
				global.Logger.Error("Failed to send WebSocket notification",
					zap.Error(err),
					zap.String("participant_id", participantID),
					zap.String("comment_id", comment.ID.Hex()))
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
					zap.String("comment_id", comment.ID.Hex()))
			}
		}

		if oldestUnreadMessage != nil {
			err = post2.PostCacheService().CacheTotalUnreadComments(context.Background(), post.ID.Hex(), map[string]interface{}{"total_unread_comment": &countUnreadMessage, "oldest_unread_comment": &oldestUnreadMessage}, participantID)
		}
	}
}

func (c *commentNotificationImpl) sendNotificationByRole(comment *model.CommentReply, post *model.Post, roleSlug string, countUnreadMessage int64, oldestUnreadMessage string, totalComment int64, roleID string) {
	// User is online - send real-time WebSocket notification
	err := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
		"channel": "comment:" + roleSlug,
		"data": map[string]interface{}{
			"transaction_type":         consts.TransactionTypeCommentNotification,
			"detail":                   comment,
			"new_comment_count":        countUnreadMessage,
			"oldest_unread_message_id": oldestUnreadMessage,
			"total_comment":            totalComment,
			"message":                  fmt.Sprintf("New comment on \"%s\"", post.Title),
			"success":                  true,
		},
	})
	if err != nil {
		global.Logger.Error("Failed to send WebSocket notification",
			zap.Error(err),
			zap.String("participant_id", roleSlug),
			zap.String("comment_id", comment.ID.Hex()))
	}

	err = post2.PostCacheService().CacheTotalUnreadComments(context.Background(), post.ID.Hex(), map[string]interface{}{"total_unread_comment": countUnreadMessage, "oldest_unread_comment": oldestUnreadMessage}, roleID)
	if err == nil {
		fmt.Println(countUnreadMessage, oldestUnreadMessage, post.ID.Hex())
	}
}

func (c *commentNotificationImpl) GetPostParticipants(ctx context.Context, postID string, userID string, key string) ([]string, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, fmt.Errorf("invalid post ID: %w", err)
	}

	post, err := c.postRepo.GetPostByID(ctx, postObjectID, userID, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	participants := make([]string, 0)
	participantSet := make(map[string]bool)

	if post.OwnerID != "" && !participantSet[post.OwnerID] {
		participants = append(participants, post.OwnerID)
		participantSet[post.OwnerID] = true
	}

	for _, commenter := range post.Participants {
		if !participantSet[commenter] {
			participants = append(participants, commenter)
			participantSet[commenter] = true
		}
	}

	return participants, nil
}

func (c *commentNotificationImpl) BuildCommentNotificationPayload(comment *model.CommentReply, post *model.Post, recipientID string) types.NotificationData {
	var eventName string
	var title string
	var message string

	if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
		eventName = "comment_reply"
		title = "New Reply"
		if comment.ReplyToCommentID != nil && !comment.ReplyToCommentID.IsZero() {
			message = "Someone replied to your comment"
		} else {
			message = "New reply on a post you're following"
		}
	} else {
		eventName = "new_comment"
		title = "New Comment"
		message = fmt.Sprintf("New comment on \"%s\"", post.Title)
	}

	return types.NotificationData{
		ChannelName: recipientID,
		EventName:   eventName,
		Title:       title,
		Message: types.SendNotificationMessage{
			Data: map[string]interface{}{
				"comment_id":       comment.ID.Hex(),
				"post_id":          post.ID.Hex(),
				"post_title":       post.Title,
				"commenter":        comment.Commenter,
				"reply_to_comment": comment.ReplyToComment,
				"replies":          comment.Replies,
				"parent_comment":   comment.ParentCommentID,
				"content":          comment.Content,
			},
			Message: message,
		},
	}
}
