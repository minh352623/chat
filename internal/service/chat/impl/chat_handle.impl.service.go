package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/nats"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/redis"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	BatchSize = 100
	CacheTTL  = 24 * time.Hour
)

var cacheKeyLastSeenRoom = "user_last_seen_room_%s_%s"
var cacheKeyLastMessage = "last_message_%s"

type chatHandleImpl struct {
	messageRepo  repo.IMessageRepository
	roomChatRepo repo.IChatRoomRepository
}

func NewChatHandleImpl(messageRepo repo.IMessageRepository, roomChatRepo repo.IChatRoomRepository) chat.IChanHandle {
	return &chatHandleImpl{
		messageRepo:  messageRepo,
		roomChatRepo: roomChatRepo,
	}
}

func (c *chatHandleImpl) SendMessage(ctx context.Context, data vo.SendMessageReq) error {
	if data.Message == "" || strings.TrimSpace(data.Message) == "" {
		return errors.New("message is empty")
	}
	roomChat, err := c.roomChatRepo.GetChatRoomByID(ctx, data.RoomChatID)
	if err != nil {
		return err
	}
	global.Logger.Info("roomChat", zap.Any("roomChat", roomChat))
	if roomChat.ID == "" {
		return errors.New("room chat not found")
	}
	if len(roomChat.Participants) == 0 {
		return errors.New("participants chat not found")
	}
	if !slices.Contains(roomChat.Participants, data.UserID) {
		return errors.New("user not in room chat")
	}

	// Check message permission for group rooms
	if roomChat.RoomType == model.RoomTypeGroup && roomChat.MessagePermission == model.MessagePermissionOwnerOnly {
		if roomChat.OwnerID != data.UserID {
			return errors.New("only room owner can send messages in this group")
		}
	}

	subject := fmt.Sprintf("chat.room.%s", data.RoomChatID)
	// errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
	// 	"channel": "user:" + data.UserID,
	// 	"data": map[string]interface{}{
	// 		"transaction_type": consts.TransactionTypeChat,
	// 		"key":              data.Key,
	// 		"message":          "Đang gửi tin nhắn",
	// 		"success":          true,
	// 	},
	// 	"timestamp": time.Now().Unix(),
	// })
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("SendMessage", zap.Any("error", r))
			}
		}()
		err = c.CheckLastSeenRoom(ctx, vo.CheckLastSeenRoomReq{RoomChatID: data.RoomChatID, UserID: data.UserID, IsInRoom: true})
		if err != nil {
			global.Logger.Error("error checking last seen room", zap.Error(err))
		}

	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("CheckLastSeenRoomAdmin", zap.Any("error", r))
			}
		}()
		// sleep 100 milliseconds
		time.Sleep(150 * time.Millisecond)
		err := nats.NatsService().Publish(ctx, subject, data)
		if err != nil {
			global.Logger.Error("Publish", zap.Any("error", err))
		}
	}()

	return nil
}

func (c *chatHandleImpl) HandleMessage(ctx context.Context, data vo.SendMessageReq) error {
	global.Logger.Info("dataHandleMessage", zap.Any("data", data))

	// 1. Prepare data using errgroup
	eg, egCtx := errgroup.WithContext(ctx)
	var (
		message  *model.Message
		roomChat *model.ChatRoom
	)

	eg.Go(func() error {
		var err error
		// Use egCtx for cancellation propagation
		message, err = c.messageRepo.CreateMessage(egCtx, &model.Message{
			RoomID:    data.RoomChatID,
			Content:   data.Message,
			SenderID:  data.UserID,
			Type:      data.TypeMessage,
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Timestamp: time.Now(),
		})
		return err
	})

	eg.Go(func() error {
		var err error
		roomChat, err = c.roomChatRepo.GetChatRoomByID(egCtx, data.RoomChatID)
		return err
	})

	if err := eg.Wait(); err != nil {
		global.Logger.Error("HandleMessage failed", zap.Error(err))
		return err
	}

	// Validate Room
	if roomChat == nil || roomChat.ID == "" {
		return errors.New("room chat not found")
	}
	if !slices.Contains(roomChat.Participants, data.UserID) {
		return errors.New("user not in room chat")
	}

	// 2. Background Tasks (Cache & Update Time) - Fire & Forget
	// Use separate context to avoid cancellation when request finishes
	bgCtx := context.WithoutCancel(ctx)
	go c.cacheLastMessage(bgCtx, data.RoomChatID, message)
	go c.updateRoomTime(bgCtx, data.RoomChatID)

	// 3. Process Notifications in Batches
	return c.processNotifications(ctx, roomChat, message, data.Key, data)
}

func (c *chatHandleImpl) SendMessageByAdmin(ctx context.Context, data vo.SendMessageByAdminReq, key string) error {
	// get user by id
	user, err := user.UserService().GetUserByID(ctx, data.UserID, key)
	if err != nil {
		return err
	}
	data.UserID = user.Role.Slug
	// check last seen room
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("CheckLastSeenRoomAdmin", zap.Any("error", r))
			}
		}()
		err = c.CheckLastSeenRoom(ctx, vo.CheckLastSeenRoomReq{RoomChatID: data.RoomChatID, UserID: data.UserID, IsInRoom: true})
		if err != nil {
			global.Logger.Error("error checking last seen room", zap.Error(err))
		}
	}()

	err = c.SendMessage(ctx, vo.SendMessageReq{
		RoomChatID:  data.RoomChatID,
		UserID:      data.UserID,
		Message:     data.Message,
		Key:         data.Key,
		TypeMessage: data.TypeMessage,
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *chatHandleImpl) SendMessageByAdminAuto(ctx context.Context, data vo.SendMessageByAdminAutoReq, key string) error {
	// get user by id
	//if user id is uuid then get user by id
	if _, err := uuid.Parse(data.UserID); err == nil {
		user, err := user.UserService().GetUserByID(ctx, data.UserID, key)
		if err != nil {
			return err
		}
		data.UserID = user.Role.Slug
	}
	// check last seen room
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("CheckLastSeenRoomAdmin", zap.Any("error", r))
			}
		}()
		err := c.CheckLastSeenRoom(ctx, vo.CheckLastSeenRoomReq{RoomChatID: data.RoomChatID, UserID: data.UserID, IsInRoom: true})
		if err != nil {
			global.Logger.Error("error checking last seen room", zap.Error(err))
		}
	}()

	err := c.SendMessage(ctx, vo.SendMessageReq{
		RoomChatID:  data.RoomChatID,
		UserID:      data.UserID,
		Message:     data.Message,
		Key:         data.Key,
		TypeMessage: data.TypeMessage,
		Description: data.Description,
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *chatHandleImpl) CreateChatRoom(ctx context.Context, data model.ChatRoom) (model.ChatRoom, error) {
	room, err := c.roomChatRepo.CreateChatRoomOneToOne(&data)
	if err != nil {
		return model.ChatRoom{}, err
	}
	// create chat room user
	for _, participant := range data.Participants {
		err = chat.ChatRoomUserService().CreateChatRoomUser(ctx, data.ID, participant, data.ApiKey)
		if err != nil {
			return model.ChatRoom{}, err
		}
	}
	return *room, nil
}

func (c *chatHandleImpl) CheckLastSeenRoom(ctx context.Context, data vo.CheckLastSeenRoomReq) error {
	cacheKey := fmt.Sprintf(cacheKeyLastSeenRoom, data.RoomChatID, data.UserID)
	second := 60 * 1.5
	if data.IsInRoom {
		err := chat.ChatRoomUserService().UpdateMessageNewCount(ctx, data.RoomChatID, data.UserID, 0, data.ApiKey)
		if err != nil {
			return err
		}
		// set cache
		data := map[string]interface{}{
			"is_in_room":   true,
			"user_id":      data.UserID,
			"room_chat_id": data.RoomChatID,
			"last_seen_at": time.Now(),
		}
		dataJson, err := json.Marshal(data)
		if err != nil {
			return err
		}
		err = redis.RedisService().Set(ctx, cacheKey, string(dataJson), time.Duration(second)*time.Second)
		if err != nil {
			return err
		}
		if err != nil {
			return err
		}
		return nil
	}
	// remove cache
	err := redis.RedisService().Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

func (c *chatHandleImpl) CheckLastSeenRoomAdmin(ctx context.Context, data vo.CheckLastSeenRoomReq, key string) error {
	user, err := user.UserService().GetUserByID(ctx, data.UserID, key)
	if err != nil {
		return err
	}
	data.UserID = user.Role.Slug
	return c.CheckLastSeenRoom(ctx, data)
}

func (c *chatHandleImpl) UnsendMessage(ctx context.Context, messageID string, userID string, apiKey string) error {
	// 1. Get message
	message, err := c.messageRepo.GetMessageById(messageID)
	if err != nil {
		return err
	}
	if message == nil {
		return errors.New("message not found")
	}

	// 2. Check permission (only sender can unsend)
	if message.SenderID != userID {
		return errors.New("permission denied: only sender can unsend message")
	}

	// 3. Update message in DB
	err = c.messageRepo.UnsendMessage(messageID, message.RoomID)
	if err != nil {
		return err
	}

	message.Content = "Tin nhắn đã bị thu hồi"
	message.Type = "removed"
	message.UpdatedAt = time.Now()

	roomChat, err := c.roomChatRepo.GetChatRoomByID(ctx, message.RoomID)
	if err != nil {
		global.Logger.Error("GetChatRoomByID error", zap.Error(err))
		return nil // Non-blocking, just skip notification
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("UnsendMessage Notification", zap.Any("error", r))
			}
		}()

		// Notify participants
		dataOnline, _ := notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)

		for _, p := range roomChat.Participants {
			// Skip valid check for brevity, assuming string ID
			if slices.Contains(dataOnline.Users, p) {
				_ = notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
					"channel": "user:" + p,
					"data": map[string]interface{}{
						"transaction_type": consts.TransactionTypeChat, // Or a new type if existed
						"action":           "unsend_message",           // Custom field to distinguish
						"detail":           message,
						"message":          "Tin nhắn đã bị thu hồi",
						"success":          true,
					},
					"timestamp": time.Now().Unix(),
				})
			}
		}
	}()

	return nil
}

// Separate function for caching
func (c *chatHandleImpl) cacheLastMessage(ctx context.Context, roomID string, message *model.Message) {
	defer func() {
		if r := recover(); r != nil {
			global.Logger.Error("cacheLastMessage panic", zap.Any("error", r))
		}
	}()

	msgBytes, _ := json.Marshal(message)
	key := fmt.Sprintf(cacheKeyLastMessage, roomID)
	// CacheTTL defined at top of file
	if err := redis.RedisService().Set(ctx, key, string(msgBytes), CacheTTL); err != nil {
		global.Logger.Error("cacheLastMessage error", zap.Error(err))
	}
}

// Separate function for updating room time
func (c *chatHandleImpl) updateRoomTime(ctx context.Context, roomID string) {
	defer func() {
		if r := recover(); r != nil {
			global.Logger.Error("updateRoomTime panic", zap.Any("error", r))
		}
	}()
	if err := c.roomChatRepo.UpdateTimeUpdatedAtChatRoom(roomID); err != nil {
		global.Logger.Error("updateRoomTime error", zap.Error(err))
	}
}

// Extracted notification logic
func (c *chatHandleImpl) processNotifications(ctx context.Context, room *model.ChatRoom, msg *model.Message, key string, reqData vo.SendMessageReq) error {
	dataOnline, err := notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)
	if err != nil {
		return err
	}

	totalParticipants := len(room.Participants)
	totalBatches := (totalParticipants + BatchSize - 1) / BatchSize

	// Create a worker pool or just batch loop
	var wg sync.WaitGroup

	for i := 0; i < totalBatches; i++ {
		start := i * BatchSize
		end := min((i+1)*BatchSize, totalParticipants)
		batch := room.Participants[start:end]

		wg.Add(len(batch))
		for _, pID := range batch {
			go func(participantID string) {
				defer wg.Done()
				c.notifySingleUser(ctx, participantID, room, msg, key, reqData, dataOnline.Users)
			}(pID)
		}
		wg.Wait() // Batch throttling
	}
	return nil
}

// Core notification logic per user
func (c *chatHandleImpl) notifySingleUser(ctx context.Context, userID string, room *model.ChatRoom, msg *model.Message, key string, reqData vo.SendMessageReq, onlineUsers []string) {
	defer func() {
		if r := recover(); r != nil {
			global.Logger.Error("notifySingleUser panic", zap.Any("p", userID), zap.Any("error", r))
		}
	}()

	// Case 1: Sender
	if userID == msg.SenderID {
		errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
			"channel": "user:" + userID,
			"data": map[string]interface{}{
				"transaction_type":  consts.TransactionTypeChat,
				"detail":            msg,
				"key":               key,
				"message":           "You sent a message successfully",
				"success":           true,
				"new_message_count": 0,
			},
			"timestamp": time.Now().Unix(),
		})
		if errSend != nil {
			global.Logger.Error("error sending notification to sender", zap.Error(errSend))
		}
		return
	}

	// Case 2: Receiver
	// Check last seen room
	cacheKey := fmt.Sprintf(cacheKeyLastSeenRoom, room.ID, userID)
	lastSeenRoom, err := redis.RedisService().Get(ctx, cacheKey)
	newMessageCount := 0

	if err != nil || lastSeenRoom == "" {
		// Get new message count
		newMessageCount, err = chat.ChatRoomUserService().GetNumberOfMessageNew(ctx, room.ID, userID, room.ApiKey)
		if err != nil {
			global.Logger.Error("error getting new message count", zap.Error(err))
		}
		newMessageCount++

		// Update new message count async
		go func() {
			defer func() {
				if r := recover(); r != nil {
					global.Logger.Error("UpdateMessageNewCount", zap.Any("error", r))
				}
			}()
			err = chat.ChatRoomUserService().UpdateMessageNewCount(ctx, room.ID, userID, newMessageCount, room.ApiKey)
			if err != nil {
				global.Logger.Error("error updating new message count", zap.Error(err))
			}
		}()
	}

	// Send Notification (Socket or FCM)
	pUuid, errParse := uuid.Parse(userID)
	if errParse == nil {
		if slices.Contains(onlineUsers, userID) {
			// Online: Send Socket
			errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "user:" + userID,
				"data": map[string]interface{}{
					"transaction_type":  consts.TransactionTypeChat,
					"detail":            msg,
					"message":           "You have a new message",
					"success":           true,
					"new_message_count": newMessageCount,
				},
				"timestamp": time.Now().Unix(),
			})
			if errSend != nil {
				global.Logger.Error("error sending socket notification", zap.Error(errSend))
			}
		} else {
			// Offline: Send FCM
			body := reqData.Message
			if reqData.Description != "" {
				body = reqData.Description
			}
			_, errSend := notification.NotificationHandler().SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
				SubscriberIDs: []uuid.UUID{pUuid},
				Title:         room.Name,
				Body:          body,
			})
			if errSend != nil {
				global.Logger.Error("error sending FCM notification", zap.Error(errSend))
			}
		}
	} else {
		// Not a UUID (System user?): Send Socket
		errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
			"channel": "user:" + userID,
			"data": map[string]interface{}{
				"transaction_type":  consts.TransactionTypeChat,
				"detail":            msg,
				"message":           "You have a new message",
				"success":           true,
				"new_message_count": newMessageCount,
			},
			"timestamp": time.Now().Unix(),
		})
		if errSend != nil {
			global.Logger.Error("error sending socket notification (non-uuid)", zap.Error(errSend))
		}
	}
}
