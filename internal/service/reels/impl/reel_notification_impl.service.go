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

type reelNotification struct {
	reelRepo        repo.IReelRepository
	peerTubeService peertube.IPeerTubeService
}

func NewNotificationImpl(reelRepo repo.IReelRepository, peerTubeService peertube.IPeerTubeService) reels.IReelNotificationService {
	return &reelNotification{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
	}
}

func (c *reelNotification) SendApprovedReelNotification(ctx context.Context, reel *model.ReelBaseInfo, key string, approveRes model.ApprovedReelsBaseInfo, userInfo model.JwtPayloadKc) error {
	var (
		wg              sync.WaitGroup
		err             error
		ownerMapping    *model.PeerTubeUserMapping
		approverMapping *model.PeerTubeUserMapping
		approver        *vo.UserDto
		dataOnline      types.UsersOnlineRes
	)

	wg.Add(3)
	go func() {
		defer wg.Done()
		approver, err = user.UserService().GetUserByID(ctx, approveRes.ApprovedBy, key)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		ownerMapping, err = c.peerTubeService.GetPeerTubeUserMapping(ctx, reel.OwnerID)
		if err != nil {
			return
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
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	approverMapping, err = c.peerTubeService.GetPeerTubeUserMapping(ctx, approver.ID.String(), userInfo)
	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	err = c.notifyApproveReelToUser(ctx, &approveRes, reel, reel.OwnerID, dataOnline.Users, approver)
	if err != nil {
		return err
	}

	fmt.Println("ApproveInfo")
	fmt.Println("ApproveInfo", approverMapping, ownerMapping)

	if err := notification.NotificationService().CreateReelApproveNotification(context.Background(), approveRes.ID.Hex(),
		[]string{reel.OwnerID}, ownerMapping.AccountID,
		approverMapping.AccountID, reel.ID); err != nil {
		return err
	}

	global.Logger.Info("Approve reel notifications sent successfully")
	return nil
}

func (c *reelNotification) notifyApproveReelToUser(ctx context.Context, approveReel *model.ApprovedReelsBaseInfo, reel *model.ReelBaseInfo, participantID string, onlineUsers []string, approver *vo.UserDto) error {
	_, err := uuid.Parse(participantID)
	if err == nil {
		notificationPayload := c.BuildApproveNotificationPayload(approveReel, reel, participantID, approver)

		if slices.Contains(onlineUsers, participantID) {
			// User is online - send real-time WebSocket notification
			notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "user:" + participantID,
				"data": map[string]interface{}{
					"transaction_type": consts.ApprovedReelNotification,
					//"owner":            *reel.Owner,
					"detail": *reel,
					"approver": model.AuthorBaseInfoDto{
						ID:        approver.ID,
						Email:     approver.Email,
						FirstName: approver.FirstName,
						LastName:  approver.LastName,
						Avatar:    approver.Avatar,
					},
					"reel_id":      reel.ID,
					"reel_title":   reel.Title,
					"reel_content": reel.Content,
					"message":      fmt.Sprintf("Approved \"%s\"", reel.Title),
					"success":      true,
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
	return nil
}

func (c *reelNotification) SendCommentNotifications(ctx context.Context, comment *model.PeerTubeComment, reel *model.ReelResponse, key string, userID string) error {
	var (
		wg                         sync.WaitGroup
		err                        error
		replyToCommentNotification *model.ReelNotification
		//owner                      *vo.UserDto
		ownerMapping           *model.PeerTubeUserMapping
		commenter              *vo.UserDto
		commenterMapping       *model.PeerTubeUserMapping
		parentCommenterMapping *model.PeerTubeUserMapping
		dataOnline             types.UsersOnlineRes
	)

	filteredParticipants := make([]string, 0)

	wg.Add(5)
	//go func() {
	//	defer wg.Done()
	//	owner, err = user.UserService().GetUserByID(ctx, reel.OwnerID, key)
	//	if err != nil {
	//		return
	//	}
	//}()
	go func() {
		defer wg.Done()
		if reel.Owner != nil {
			ownerMapping, err = c.peerTubeService.GetPeerTubeUserMapping(ctx, reel.Owner.ID.String())
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		if comment.InReplyToID != 0 {
			replyToCommentNotification, err = notification.NotificationService().GetReelCommentNotificationByCommentID(ctx, comment.InReplyToID)
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		commenterMapping, err = c.peerTubeService.FindUserMappingByAccountID(ctx, comment.Account.ID)
		if err != nil {
			global.Logger.Error("Failed to get post participants", zap.Error(err))
		}
	}()
	go func() {
		defer wg.Done()
		commenter, err = user.UserService().GetUserByID(ctx, userID, key)
		if err != nil {
			return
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
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	if replyToCommentNotification != nil {
		parentCommenterMapping, err = c.peerTubeService.FindUserMappingByAccountID(ctx, replyToCommentNotification.PeerTubeSenderAccountID)
		if err != nil {
			global.Logger.Error("Failed to get post participants", zap.Error(err))
			return err
		}
		if comment.InReplyToID != 0 {
			if comment.Account.ID != parentCommenterMapping.AccountID {
				filteredParticipants = append(filteredParticipants, parentCommenterMapping.UserID)
			}
		}
	} else {
		if ownerMapping != nil {
			parentCommenterMapping = ownerMapping
			if comment.Account.ID != ownerMapping.AccountID {
				filteredParticipants = append(filteredParticipants, reel.OwnerID)
			}
		}
	}

	if len(filteredParticipants) == 0 {
		global.Logger.Info("No participants to notify for reel comment")
		return nil
	}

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
				c.notifyNewCommentToUser(ctx, comment, reel, p, dataOnline.Users, commenter)
			}(participant)
		}
		wg.Wait()
	}

	if err := notification.NotificationService().CreateReelNotification(context.Background(), comment.ID,
		filteredParticipants, parentCommenterMapping.AccountID,
		commenterMapping.AccountID, reel.ID); err != nil {
	}

	global.Logger.Info("Comment notifications sent successfully", zap.Int("recipients", len(filteredParticipants)))
	return nil
}

func (c *reelNotification) notifyNewCommentToUser(ctx context.Context, comment *model.PeerTubeComment, post *model.ReelResponse, participantID string, onlineUsers []string, commenter *vo.UserDto) {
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

func (c *reelNotification) BuildApproveNotificationPayload(approve *model.ApprovedReelsBaseInfo, post *model.ReelBaseInfo, recipientID string, approver *vo.UserDto) types.NotificationData {
	var eventName string
	var title string
	var message string

	eventName = "new_approve"
	title = "New Alert"
	message = fmt.Sprintf("New approved reel on \"%s\"", post.Title)

	return types.NotificationData{
		ChannelName: recipientID,
		EventName:   eventName,
		Title:       title,
		Message: types.SendNotificationMessage{
			Data: map[string]interface{}{
				"reel_id":     post.ID,
				"reel_title":  post.Title,
				"approved_at": approve.CreatedAt,
				"approver": model.AuthorBaseInfoDto{
					ID:        approver.ID,
					Email:     approver.Email,
					FirstName: approver.FirstName,
					LastName:  approver.LastName,
					Avatar:    approver.Avatar,
				},
				"content": post.Content,
			},
			Message: message,
		},
	}
}

func (c *reelNotification) BuildCommentNotificationPayload(comment *model.PeerTubeComment, post *model.ReelResponse, recipientID string, commenter *vo.UserDto) types.NotificationData {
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
