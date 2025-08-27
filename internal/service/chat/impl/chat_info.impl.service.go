package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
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

func (s *chatInfoImplService) GetRoomsChatByUserForAdmin(ctx context.Context, data vo.GetRoomsChatByUserReq) (*[]model.ChatRoom, error) {
	// find role of user
	// get user by id
	user, err := user.UserService().GetUserByID(ctx, data.UserID)
	if err != nil {
		return nil, err
	}
	chatRooms, err := s.chatRoomRepo.GetChatRoomByParticipants([]string{user.Role.Slug})
	if err != nil {
		return nil, err
	}
	return chatRooms, nil
}

func (s *chatInfoImplService) GetDetailParticipantChatByRoomChat(ctx context.Context, roomChatID string) (vo.GetDetailParticipantChatByRoomChatReq, error) {
	// get room chat by id
	roomChat, err := s.chatRoomRepo.GetChatRoomByID(roomChatID)
	if err != nil {
		return vo.GetDetailParticipantChatByRoomChatReq{}, err
	}
	// get user by id
	if len(roomChat.Participants) == 0 {
		return vo.GetDetailParticipantChatByRoomChatReq{}, errors.New("room chat not found")
	}
	participants := []vo.Participant{}
	wg := sync.WaitGroup{}
	for _, participant := range roomChat.Participants {
		wg.Add(1)
		go func(participant string) {
			defer wg.Done()
			// check type of participant is uuid
			if _, err := uuid.Parse(participant); err == nil {
				// get user by id
				user, err := user.UserService().GetUserByID(ctx, participant)
				if err != nil {
					return
				}
				participants = append(participants, vo.Participant{
					UserID: user.ID.String(),
					Name:   user.FirstName + " " + user.LastName,
					Avatar: user.Avatar,
					Role:   user.Role.Name,
				})
			} else {
				role, err := user.UserService().GetRoleBySlug(ctx, participant)
				if err != nil {
					return
				}
				participants = append(participants, vo.Participant{
					UserID: role.Slug,
					Name:   role.Name,
					Role:   role.Slug,
					Avatar: role.Logo,
				})
			}
		}(participant)
	}
	wg.Wait()

	return vo.GetDetailParticipantChatByRoomChatReq{
		Participants: participants,
	}, nil
}
