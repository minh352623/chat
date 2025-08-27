package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/vo"
	"time"
)

type chatInfoImplService struct {
	chatRoomRepo repo.IChatRoomRepository
	messageRepo  repo.IMessageRepository
}

func NewChatInfoImplService(chatRoomRepo repo.IChatRoomRepository, messageRepo repo.IMessageRepository) chat.IChatInfo {
	return &chatInfoImplService{chatRoomRepo: chatRoomRepo, messageRepo: messageRepo}
}

func (s *chatInfoImplService) GetRoomsChatByUser(ctx context.Context, data vo.GetRoomsChatByUserReq) (*[]model.ChatRoom, error) {
	chatRooms, err := s.chatRoomRepo.GetChatRoomByParticipants([]string{data.UserID})
	if err != nil {
		return nil, err
	}
	return chatRooms, nil
}

func (s *chatInfoImplService) GetMessagesByRoomChat(ctx context.Context, data vo.GetMessagesByRoomChatReq) ([]*model.Message, error) {
	// max limit 100
	if data.Limit > 100 {
		data.Limit = 100
	}
	if data.LastTimeMessage.IsZero() {
		data.LastTimeMessage = time.Now()
	}
	messages, err := s.messageRepo.GetMessagesByRoomID(data.RoomChatID, data.Limit, data.LastTimeMessage)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *chatInfoImplService) GetDetailParticipantChatByRoomChat(ctx context.Context, roomChatID string) (vo.GetDetailParticipantChatByRoomChatReq, error) {
	return vo.GetDetailParticipantChatByRoomChatReq{}, nil
}
