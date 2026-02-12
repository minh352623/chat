package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	modelChatUser "ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/redis"
	"ecom/internal/vo"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

type chatRoomUserImplService struct {
	chatRoomUserRepo repo.IChatRoomUserRepository
	chatRoomRepo     repo.IChatRoomRepository
}

var cacheKeyMessageNew = "chat_room_user_number_message_new_%s"

func NewChatRoomUserImplService(chatRoomUserRepo repo.IChatRoomUserRepository, chatRoomRepo repo.IChatRoomRepository) chat.IChatRoomUserService {
	return &chatRoomUserImplService{
		chatRoomUserRepo: chatRoomUserRepo,
		chatRoomRepo:     chatRoomRepo,
	}
}

func (s *chatRoomUserImplService) GetNumberOfMessageNew(ctx context.Context, roomID string, userID string, apiKey string) (messageNew int, err error) {
	cacheKey := fmt.Sprintf(cacheKeyMessageNew, userID)
	second := 60 * 10
	cacheValue, err := redis.RedisService().Get(ctx, cacheKey)
	if err == nil && cacheValue != "" {
		data := map[string]int{}
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			messageNew = 0
			if _, ok := data[roomID]; ok {
				messageNew = data[roomID]
			}
			return messageNew, nil
		}
	}
	fmt.Println("cacheKeyGetNumberOfMessageNew", cacheKey)
	err = redis.RedisService().WithDistributedLock(ctx, cacheKey, int64(second), func(ctx context.Context) error {
		messageNew, err = s.chatRoomUserRepo.GetNumberOfMessageNew(roomID, userID, apiKey)
		if err != nil {
			return err
		}
		cacheValue, err := json.Marshal(messageNew)
		if err != nil {
			return err
		}
		err = redis.RedisService().Set(ctx, cacheKey, cacheValue, time.Duration(second)*time.Second)
		if err != nil {
			return err
		}
		return err
	})
	if err != nil {
		return 0, err
	}
	return messageNew, nil
}

func (s *chatRoomUserImplService) UpdateMessageNewCount(ctx context.Context, roomID string, userID string, messageNewCount int, apiKey string) error {
	cacheKey := fmt.Sprintf(cacheKeyMessageNew, userID)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("UpdateMessageNewCount", zap.Any("error", r))
			}
		}()
		// get and push to redis
		cacheValue, err := redis.RedisService().Get(ctx, cacheKey)
		if err != nil {
			return
		}
		data := map[string]int{}
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			data[roomID] = messageNewCount
		} else {
			data = map[string]int{
				roomID: messageNewCount,
			}
		}
		cacheValueUpdate, err := json.Marshal(data)
		second := 60 * 10
		if err != nil {
			return
		}

		err = redis.RedisService().Set(ctx, cacheKey, string(cacheValueUpdate), time.Duration(second)*time.Second)
		if err != nil {
			return
		}
	}()
	return s.chatRoomUserRepo.UpdateMessageNewCount(roomID, userID, messageNewCount, apiKey)
}

func (s *chatRoomUserImplService) CreateChatRoomUser(ctx context.Context, roomID string, userID string, apiKey string) error {
	// check exits then update if not then create
	status := modelChatUser.StatusActive
	exists, err := s.chatRoomUserRepo.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey, &status)
	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}
	if exists != nil {
		return nil
	}
	return s.chatRoomUserRepo.CreateChatRoomUser(&model.ChatRoomUser{
		ID:              uuid.New().String(),
		ChatRoomID:      roomID,
		UserID:          userID,
		ApiKey:          apiKey,
		MessageNewCount: 0,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	})
}

func (s *chatRoomUserImplService) GetOrCreateChatRoom(ctx context.Context, data vo.GetOrCreateChatRoomReq) (model.ChatRoom, error) {
	// Sort participants to ensure consistent lookup
	sortedParticipants := make([]string, len(data.Participants))
	copy(sortedParticipants, data.Participants)
	sort.Strings(sortedParticipants)

	// Try to find existing chat room with exact participants
	existingRooms, err := s.chatRoomRepo.GetChatRoomByParticipants(sortedParticipants, data.ApiKey)
	if err != nil {
		global.Logger.Error("Error getting chat room by participants", zap.Error(err))
		return model.ChatRoom{}, err
	}

	// Check for exact match (same participants count)
	if existingRooms != nil {
		for _, room := range *existingRooms {
			if len(room.Participants) == len(sortedParticipants) {
				// Found exact match, return existing room
				return room, nil
			}
		}
	}

	// No existing room found, create new one
	newRoom := model.ChatRoom{
		ID:           uuid.New().String(),
		Name:         data.Name,
		Logo:         data.Logo,
		ApiKey:       data.ApiKey,
		Participants: sortedParticipants,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	createdRoom, err := s.chatRoomRepo.CreateChatRoomOneToOne(&newRoom)
	if err != nil {
		global.Logger.Error("Error creating chat room", zap.Error(err))
		return model.ChatRoom{}, err
	}

	// Create chat room user entries for all participants
	for _, participant := range sortedParticipants {
		err = s.CreateChatRoomUser(ctx, createdRoom.ID, participant, data.ApiKey)
		if err != nil {
			global.Logger.Error("Error creating chat room user", zap.Error(err), zap.String("participant", participant))
		}
	}

	return *createdRoom, nil
}
