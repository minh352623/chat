package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/nats"
	"ecom/internal/service/notification"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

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
	roomChat, err := c.roomChatRepo.GetChatRoomByID(data.RoomChatID)
	if err != nil {
		return err
	}
	if roomChat.ID == "" {
		return errors.New("room chat not found")
	}
	if len(roomChat.Participants) == 0 {
		return errors.New("participants chat not found")
	}
	if !slices.Contains(roomChat.Participants, data.UserID) {
		return errors.New("user not in room chat")
	}

	subject := fmt.Sprintf("chat.room.%s", data.RoomChatID)
	err = nats.NatsService().Publish(ctx, subject, data)
	if err != nil {
		return err
	}
	fmt.Println("request send message success")
	return nil
}

func (c *chatHandleImpl) HandleMessage(ctx context.Context, data vo.SendMessageReq) error {
	global.Logger.Info("dataHandleMessage", zap.Any("data", data))
	// check user in room chat

	// save message to database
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
		messageChan <- message
	}()
	go func() {
		roomChat, err := c.roomChatRepo.GetChatRoomByID(data.RoomChatID)
		if err != nil {
			errChan <- err
		}
		roomChatChan <- *roomChat
	}()

	for i := 0; i < 2; i++ {
		select {
		case message = <-messageChan:
		case roomChat = <-roomChatChan:
		case <-errChan:
			global.Logger.Error("error", zap.Error(<-errChan))
			return <-errChan
		}
	}
	if roomChat.ID == "" {
		return errors.New("room chat not found")
	}
	if len(roomChat.Participants) == 0 {
		return errors.New("participants chat not found")
	}
	if !slices.Contains(roomChat.Participants, data.UserID) {
		return errors.New("user not in room chat")
	}
	fmt.Println("message", message)
	global.Logger.Info("send notification to participant", zap.Any("roomChat", roomChat.Participants))
	// if cos 1000 participant, i want batch each 100 participant
	batchSize := 100
	totalParticipants := len(roomChat.Participants)
	totalBatches := (totalParticipants + batchSize - 1) / batchSize
	var wg sync.WaitGroup

	for batch := 0; batch < totalBatches; batch++ {
		batchParticipants := roomChat.Participants[batch*batchSize : min((batch+1)*batchSize, totalParticipants)]

		wg.Add(len(batchParticipants))
		for _, participant := range batchParticipants {
			go func(p string) {
				defer wg.Done()
				if p == data.UserID {
					return
				}

				err := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
					"channel": "user:" + p,
					"data": map[string]interface{}{
						"transaction_type": consts.TransactionTypeChat,
						"detail":           message,
						"message":          "You have a new message",
						"success":          true,
					},
				})
				if err != nil {
					global.Logger.Error("error sending notification", zap.Error(err))
				}
			}(participant)
		}
		wg.Wait()
	}
	fmt.Println("send notification to participant success")
	return nil
}

func (c *chatHandleImpl) SendMessageByAdmin(ctx context.Context, data vo.SendMessageByAdminReq) error {
	// get user by id
	user, err := user.UserService().GetUserByID(ctx, data.UserID)
	if err != nil {
		return err
	}
	data.UserID = user.Role.Slug
	err = c.SendMessage(ctx, vo.SendMessageReq{
		RoomChatID:  data.RoomChatID,
		UserID:      data.UserID,
		Message:     data.Message,
		TypeMessage: data.TypeMessage,
	})
	if err != nil {
		return err
	}
	return nil
}
