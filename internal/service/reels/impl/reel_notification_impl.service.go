package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/peertube"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"fmt"
	"slices"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type reelCommentNotification struct {
	reelRepo        repo.IReelRepository
	peerTubeService peertube.IPeerTubeService
}

func NewCommentNotificationImpl(reelRepo repo.IReelRepository, peerTubeService peertube.IPeerTubeService) reels.IReelNotificationService {
	return &reelCommentNotification{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
	}
}

func (c *reelCommentNotification) SendCommentNotifications(ctx context.Context, comment *model.PeerTubeComment, reel *model.ReelResponse, key string, userID string) error {
	var (
		wg                         sync.WaitGroup
		err                        error
		participants               []string
		replyToCommentNotification *model.ReelCommentNotification
		owner                      *vo.UserDto
		ownerMapping               *model.PeerTubeUserMapping
		commenter                  *vo.UserDto
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		owner, err = user.UserService().GetUserByID(ctx, reel.OwnerID, key)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		ownerMapping, err = c.peerTubeService.GetPeerTubeUserMapping(ctx, reel.Owner.ID.String())
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	if comment.InReplyToID != 0 {
		replyToCommentNotification, err = notification.NotificationService().GetReelCommentNotificationByCommentID(ctx, comment.InReplyToID)
	}

	filteredParticipants := make([]string, 0)

	mappedParticipant := make(map[string]bool)
	for _, participant := range participants {
		mappedParticipant[participant] = true
	}

	var (
		commenterMapping       *model.PeerTubeUserMapping
		parentCommenterMapping *model.PeerTubeUserMapping
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		commenterMapping, err = c.peerTubeService.FindUserMappingByAccountID(ctx, comment.Account.ID)
		if err != nil {
			global.Logger.Error("Failed to get post participants", zap.Error(err))
		}
	}()
	go func() {
		defer wg.Done()
		if replyToCommentNotification != nil {
			parentCommenterMapping, err = c.peerTubeService.FindUserMappingByAccountID(ctx, replyToCommentNotification.PeerTubeReceivedAccountID)
			if err != nil {
				global.Logger.Error("Failed to get post participants", zap.Error(err))
			}
		}
	}()
	wg.Wait()

	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	if replyToCommentNotification == nil {
		parentCommenterMapping = commenterMapping
	}

	if comment.InReplyToID != 0 && replyToCommentNotification != nil {
		if comment.Account.ID != replyToCommentNotification.PeerTubeSenderAccountID {
			if err != nil {
				global.Logger.Error("Failed to get post participants", zap.Error(err))
				return err
			}
			parentInfo, err := user.UserService().GetUserByID(ctx, commenterMapping.UserID, key)
			if err == nil {
				if parentInfo.Role.Slug == owner.Role.Slug {
					//filteredParticipants = append(filteredParticipants, owner.Role.Slug)
				} else {
					filteredParticipants = append(filteredParticipants, parentCommenterMapping.UserID)
				}
			}
		}

		if comment.InReplyToID != 0 && comment.Account.ID != replyToCommentNotification.PeerTubeReceivedAccountID {
			if err == nil {
				filteredParticipants = append(filteredParticipants, parentCommenterMapping.UserID)
			}
		}
	} else {
		if comment.Account.ID != ownerMapping.AccountID {
			if mappedParticipant[owner.Role.Slug] {
				filteredParticipants = append(filteredParticipants, owner.Role.Slug)
			} else {
				filteredParticipants = append(filteredParticipants, owner.ID.String())
			}
		}
	}

	if len(filteredParticipants) == 0 {
		global.Logger.Info("No participants to notify for reel comment")
		return nil
	}

	// Get online users to determine delivery method
	var dataOnline types.UsersOnlineRes
	wg.Add(2)
	go func() {
		defer wg.Done()
		commenter, err = user.UserService().GetUserByID(ctx, commenterMapping.UserID, key)
		if err != nil {
			global.Logger.Error("Failed to get post participants", zap.Error(err))
		}
	}()
	go func() {
		defer wg.Done()
		dataOnline, err = notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)
		if err != nil {
			global.Logger.Error("Failed to get online users", zap.Error(err))
			return
		}
	}()
	wg.Wait()

	if err != nil {
		global.Logger.Error("Failed to get online users", zap.Error(err))
		return err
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
				c.sendNotificationToParticipant(ctx, comment, reel, p, dataOnline.Users, commenter)
			}(participant)
		}
		wg.Wait()
	}

	if parentCommenterMapping != nil {
		if err := notification.NotificationService().CreateReelCommentNotification(context.Background(), comment,
			filteredParticipants, parentCommenterMapping.AccountID,
			ownerMapping.AccountID); err != nil {
		}
	}

	global.Logger.Info("Comment notifications sent successfully", zap.Int("recipients", len(filteredParticipants)))
	return nil
}

func (c *reelCommentNotification) sendNotificationToParticipant(ctx context.Context, comment *model.PeerTubeComment, post *model.ReelResponse, participantID string, onlineUsers []string, commenter *vo.UserDto) {
	_, err := uuid.Parse(participantID)
	if err == nil {
		notificationPayload := c.BuildCommentNotificationPayload(comment, post, participantID, commenter)

		if slices.Contains(onlineUsers, participantID) {
			// User is online - send real-time WebSocket notification
			notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "user:" + participantID,
				"data": map[string]interface{}{
					"transaction_type": consts.TransactionTypeCommentNotification,
					"detail": model.CommentReply{
						Commenter: model.AuthorBaseInfoDto{
							ID:        commenter.ID,
							Email:     commenter.Email,
							FirstName: commenter.FirstName,
							LastName:  commenter.LastName,
							Avatar:    commenter.Avatar,
						},
						Content: comment.Text,
					},
					"commenter": model.AuthorBaseInfoDto{
						ID:        commenter.ID,
						Email:     commenter.Email,
						FirstName: commenter.FirstName,
						LastName:  commenter.LastName,
						Avatar:    commenter.Avatar,
					},
					"reply_to_comment": comment.InReplyToID,
					"content":          comment.Text,
					"post_id":          post.ID,
					"post_title":       post.Title,
					"message":          fmt.Sprintf("New comment on \"%s\"", post.Title),
					"success":          true,
				},
			})
		} else {
			notification.NotificationHandler().SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
				SubscriberIDs: []uuid.UUID{uuid.MustParse(notificationPayload.ChannelName)},
				Title:         notificationPayload.Title,
				Body:          notificationPayload.Message.Message,
			})
		}
	}
}
func (c *reelCommentNotification) BuildCommentNotificationPayload(comment *model.PeerTubeComment, post *model.ReelResponse, recipientID string, commenter *vo.UserDto) types.NotificationData {
	var eventName string
	var title string
	var message string

	eventName = "new_comment"
	title = "New Comment"
	message = fmt.Sprintf("New comment on \"%s\"", post.Title)

	return types.NotificationData{
		ChannelName: recipientID,
		EventName:   eventName,
		Title:       title,
		Message: types.SendNotificationMessage{
			Data: map[string]interface{}{
				"comment_id": comment.ID,
				"post_id":    post.ID,
				"post_title": post.Title,
				"commenter": model.AuthorBaseInfoDto{
					ID:        commenter.ID,
					Email:     commenter.Email,
					FirstName: commenter.FirstName,
					LastName:  commenter.LastName,
					Avatar:    commenter.Avatar,
				},
				"reply_to_comment": comment.InReplyToID,
				"content":          comment.Text,
			},
			Message: message,
		},
	}
}
