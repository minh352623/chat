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

	"github.com/google/uuid"
	"go.uber.org/zap"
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
	fmt.Println("dataSendMessage", data)
	if data.Message == "" || strings.TrimSpace(data.Message) == "" {
		return errors.New("message is empty")
	}
	roomChat, err := c.roomChatRepo.GetChatRoomByID(data.RoomChatID)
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

	fmt.Println("request send message success")
	return nil
}

func (c *chatHandleImpl) HandleMessage(ctx context.Context, data vo.SendMessageReq) error {
	global.Logger.Info("dataHandleMessage", zap.Any("data", data))
	start := time.Now()
	var (
		message  *model.Message
		roomChat model.ChatRoom
	)
	messageChan := make(chan *model.Message, 1)
	roomChatChan := make(chan model.ChatRoom, 1)
	errChan := make(chan error, 2)
	go func() {
		message, err := c.messageRepo.CreateMessage(&model.Message{
			RoomID:    data.RoomChatID,
			Content:   data.Message,
			SenderID:  data.UserID,
			Type:      data.TypeMessage,
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Timestamp: time.Now(),
		})
		if err != nil {
			errChan <- err
		}
		// set last message to cache

		messageChan <- message
	}()
	go func() {
		roomChat, err := c.roomChatRepo.GetChatRoomByID(data.RoomChatID)
		if err != nil {
			errChan <- err
		}
		roomChatChan <- *roomChat
	}()

	for range 2 {
		select {
		case message = <-messageChan:
		case roomChat = <-roomChatChan:
		case <-errChan:
			global.Logger.Error("error", zap.Error(<-errChan))
			return <-errChan
		}
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("SetLastMessageToCache", zap.Any("error", r))
			}
		}()
		cacheKeyLastMessage := fmt.Sprintf(cacheKeyLastMessage, data.RoomChatID)
		messageJson, err := json.Marshal(message)
		if err != nil {
			global.Logger.Error("error marshalling message", zap.Error(err))
		}
		err = redis.RedisService().Set(ctx, cacheKeyLastMessage, string(messageJson), time.Duration(60*60*24)*time.Second)
		if err != nil {
			global.Logger.Error("error setting last message to cache", zap.Error(err))
		}
	}()

	if roomChat.ID == "" {
		return errors.New("room chat not found")
	}
	if len(roomChat.Participants) == 0 {
		return errors.New("participants chat not found")
	}
	if !slices.Contains(roomChat.Participants, data.UserID) {
		return errors.New("user not in room chat")
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("UpdateTimeUpdatedAtChatRoom", zap.Any("error", r))
			}
		}()
		err := c.roomChatRepo.UpdateTimeUpdatedAtChatRoom(data.RoomChatID)
		if err != nil {
			global.Logger.Error("error updating time updated at chat room", zap.Error(err))
		}
	}()
	batchSize := 100
	totalParticipants := len(roomChat.Participants)
	totalBatches := (totalParticipants + batchSize - 1) / batchSize
	var wg sync.WaitGroup
	dataOnline, errOnline := notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)
	if errOnline != nil {
		return errOnline
	}
	for batch := range totalBatches {
		batchParticipants := roomChat.Participants[batch*batchSize : min((batch+1)*batchSize, totalParticipants)]

		wg.Add(len(batchParticipants))
		for _, participant := range batchParticipants {
			go func(p string) {
				defer wg.Done()
				if p == data.UserID {
					errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
						"channel": "user:" + p,
						"data": map[string]interface{}{
							"transaction_type":  consts.TransactionTypeChat,
							"detail":            message,
							"key":               data.Key,
							"message":           "You sent a message successfully",
							"success":           true,
							"new_message_count": 0,
						},
						"timestamp": time.Now().Unix(),
					})
					if errSend != nil {
						global.Logger.Error("error sending notification", zap.Error(errSend))
					}
					return
				}
				// check last seen room
				cacheKeyLastSeenRoom := fmt.Sprintf(cacheKeyLastSeenRoom, data.RoomChatID, p)
				lastSeenRoom, err := redis.RedisService().Get(ctx, cacheKeyLastSeenRoom)
				newMessageCount := 0
				if err != nil || lastSeenRoom == "" {
					// get new message count
					newMessageCount, err = chat.ChatRoomUserService().GetNumberOfMessageNew(ctx, data.RoomChatID, p, roomChat.ApiKey)
					if err != nil {
						global.Logger.Error("error getting new message count", zap.Error(err))
					}
					newMessageCount++
					// update new message count
					go func() {
						defer func() {
							if r := recover(); r != nil {
								global.Logger.Error("UpdateMessageNewCount", zap.Any("error", r))
							}
						}()
						err = chat.ChatRoomUserService().UpdateMessageNewCount(ctx, data.RoomChatID, p, newMessageCount, roomChat.ApiKey)
						if err != nil {
							global.Logger.Error("error updating new message count", zap.Error(err))
						}
					}()
				}
				//check type uuid
				if pUuid, err := uuid.Parse(p); err == nil {
					if slices.Contains(dataOnline.Users, p) {
						errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
							"channel": "user:" + p,
							"data": map[string]interface{}{
								"transaction_type":  consts.TransactionTypeChat,
								"detail":            message,
								"message":           "You have a new message",
								"success":           true,
								"new_message_count": newMessageCount,
							},
							"timestamp": time.Now().Unix(),
						})
						if errSend != nil {
							global.Logger.Error("error sending notification", zap.Error(errSend))
						}
					} else {
						body := data.Message
						if data.Description != "" {
							body = data.Description
						}
						_, errSend := notification.NotificationHandler().SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
							SubscriberIDs: []uuid.UUID{pUuid},
							Title:         roomChat.Name,
							Body:          body,
						})
						if errSend != nil {
							global.Logger.Error("error sending notification", zap.Error(errSend))
						}
					}
				} else {
					errSend := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
						"channel": "user:" + p,
						"data": map[string]interface{}{
							"transaction_type":  consts.TransactionTypeChat,
							"detail":            message,
							"message":           "You have a new message",
							"success":           true,
							"new_message_count": newMessageCount,
						},
						"timestamp": time.Now().Unix(),
					})
					if errSend != nil {
						global.Logger.Error("error sending notification", zap.Error(errSend))
					}
				}

			}(participant)
		}
		wg.Wait()
	}
	fmt.Println("timeHandleMessage", time.Since(start))
	fmt.Println("send notification to participant success")
	return nil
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
	fmt.Println("cacheKey", cacheKey)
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
		fmt.Println("set cache success")
		return nil
	}
	// remove cache
	fmt.Println("remove cache", cacheKey)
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
