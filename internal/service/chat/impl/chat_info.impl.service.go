package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/redis"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type chatInfoImplService struct {
	chatRoomRepo     repo.IChatRoomRepository
	messageRepo      repo.IMessageRepository
	chatRoomUserRepo repo.IChatRoomUserRepository
}

func NewChatInfoImplService(chatRoomRepo repo.IChatRoomRepository, messageRepo repo.IMessageRepository, chatRoomUserRepo repo.IChatRoomUserRepository) chat.IChatInfo {
	return &chatInfoImplService{chatRoomRepo: chatRoomRepo, messageRepo: messageRepo, chatRoomUserRepo: chatRoomUserRepo}
}

func (s *chatInfoImplService) GetRoomsChatByUser(ctx context.Context, data vo.GetRoomsChatByUserReq) ([]vo.GetRoomsChatByUserRes, error) {
	var (
		chatRooms     *[]model.ChatRoom
		chatRoomsUser *[]model.ChatRoomUser
	)
	chatRoomsChan := make(chan *[]model.ChatRoom, 1)
	chatRoomsUserChan := make(chan *[]model.ChatRoomUser, 1)
	errChan := make(chan error, 2)
	go func() {
		chatRooms, err := s.chatRoomRepo.GetChatRoomByParticipants([]string{data.UserID}, data.ApiKey)
		if err != nil {
			errChan <- err
		}
		chatRoomsChan <- chatRooms
	}()
	go func() {
		chatRoomsUser, err := s.chatRoomUserRepo.GetChatRoomUserByUserID(data.UserID, false, data.ApiKey)
		if err != nil {
			errChan <- err
		}
		chatRoomsUserChan <- chatRoomsUser
	}()

	for i := 0; i < 2; i++ {
		select {
		case err := <-errChan:
			return nil, err
		case chatRooms = <-chatRoomsChan:
		case chatRoomsUser = <-chatRoomsUserChan:
		}
	}
	// convert chat rooms user to map string to chat room user
	chatRoomsUserMap := make(map[string]int)
	for _, chatRoomUser := range *chatRoomsUser {
		chatRoomsUserMap[chatRoomUser.ChatRoomID] = chatRoomUser.MessageNewCount
	}
	chatRoomsRes := []vo.GetRoomsChatByUserRes{}
	for _, chatRoom := range *chatRooms {
		newMessageNewCount := 0
		if _, ok := chatRoomsUserMap[chatRoom.ID]; ok {
			newMessageNewCount = chatRoomsUserMap[chatRoom.ID]
		}
		chatRoomsRes = append(chatRoomsRes, vo.GetRoomsChatByUserRes{
			ID:              chatRoom.ID,
			Name:            chatRoom.Name,
			Logo:            chatRoom.Logo,
			ApiKey:          chatRoom.ApiKey,
			Participants:    chatRoom.Participants,
			CreatedAt:       chatRoom.CreatedAt,
			UpdatedAt:       chatRoom.UpdatedAt,
			MessageNewCount: newMessageNewCount,
		})
	}

	wg := sync.WaitGroup{}
	lenChatRoomsRes := len(chatRoomsRes)
	for i := 0; i < lenChatRoomsRes; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			lastMessage, err := s.messageRepo.GetLastMessageByRoomID(chatRoomsRes[index].ID)
			if err != nil {
				return
			}
			chatRoomsRes[index].LastMessage = lastMessage
		}(i)
	}
	wg.Wait()
	return chatRoomsRes, nil
}

func (s *chatInfoImplService) GetMessagesByRoomChat(ctx context.Context, data vo.GetMessagesByRoomChatReq) (vo.GetMessagesByRoomChatRes, error) {
	// max limit 100
	if data.Limit > 100 {
		data.Limit = 100
	}
	if data.LastTimeMessage.IsZero() {
		data.LastTimeMessage = time.Now()
	}

	// Security check for group rooms with JoinModeApproval
	room, err := s.chatRoomRepo.GetChatRoomByID(ctx, data.RoomChatID)
	if err != nil {
		return vo.GetMessagesByRoomChatRes{}, err
	}

	if room.RoomType == model.RoomTypeGroup && room.JoinMode == model.JoinModeApproval {
		status, err := s.chatRoomUserRepo.GetMemberStatus(data.RoomChatID, data.UserID, room.ApiKey)
		if err != nil || status != model.StatusActive {
			return vo.GetMessagesByRoomChatRes{}, errors.New("chỉ thành viên trong nhóm mới có quyền xem tin nhắn")
		}
	}

	var (
		messages []*model.Message
		total    int64
	)
	messageChan := make(chan []*model.Message, 1)
	totalChan := make(chan int64, 1)
	errChan := make(chan error, 2)
	go func() {
		messages, err := s.messageRepo.GetMessagesByRoomID(data.RoomChatID, data.Limit, data.LastTimeMessage)
		if err != nil {
			errChan <- err
		}
		messageChan <- messages
	}()
	go func() {
		total, err := s.messageRepo.CountMessagesByRoomID(data.RoomChatID)
		if err != nil {
			errChan <- err

		}
		totalChan <- total
	}()

	for i := 0; i < 2; i++ {
		select {
		case err := <-errChan:
			return vo.GetMessagesByRoomChatRes{}, err
		case messages = <-messageChan:
		case total = <-totalChan:
		}
	}

	return vo.GetMessagesByRoomChatRes{
		Messages: messages,
		Total:    int(total),
	}, nil
}

func (s *chatInfoImplService) GetRoomsChatByUserForAdminOnlyUnread(ctx context.Context, data vo.GetRoomsChatByUserReq) (dataRes []vo.GetRoomsChatByUserRes, err error) {
	// get chat room user by user id
	chatRoomsUser, err := s.chatRoomUserRepo.GetChatRoomUserByUserID(data.UserID, true, data.ApiKey)
	if err != nil {
		return nil, err
	}
	// get chat room by id
	ids := []string{}
	chatRoomsUserMap := make(map[string]int)
	for _, chatRoomUser := range *chatRoomsUser {
		ids = append(ids, chatRoomUser.ChatRoomID)
		chatRoomsUserMap[chatRoomUser.ChatRoomID] = chatRoomUser.MessageNewCount
	}
	chatRooms, err := s.chatRoomRepo.GetChatRoomsByIds(ids)
	if err != nil {
		return nil, err
	}
	// get message by room id

	chatRoomsRes := []vo.GetRoomsChatByUserRes{}
	for _, chatRoom := range *chatRooms {
		chatRoomsRes = append(chatRoomsRes, vo.GetRoomsChatByUserRes{
			ID:              chatRoom.ID,
			Name:            chatRoom.Name,
			Logo:            chatRoom.Logo,
			ApiKey:          chatRoom.ApiKey,
			Participants:    chatRoom.Participants,
			CreatedAt:       chatRoom.CreatedAt,
			UpdatedAt:       chatRoom.UpdatedAt,
			MessageNewCount: chatRoomsUserMap[chatRoom.ID],
		})
	}
	return chatRoomsRes, nil
}

func (s *chatInfoImplService) GetRoomsChatByUserForAdmin(ctx context.Context, data vo.GetRoomsChatByUserReq, key string) (dataRes []vo.GetRoomsChatByUserRes, err error) {
	// find role of user
	// get user by id
	// check if user id is uuid, if is uuid, then get user by id, if not, then get role by slug
	var userInfo *vo.UserDto
	if _, err := uuid.Parse(data.UserID); err == nil {
		userInfo, err = user.UserService().GetUserByID(ctx, data.UserID, key)
		if err != nil {
			return nil, err
		}
	} else {
		roleInfo, err := user.UserService().GetRoleBySlug(ctx, data.UserID, key)
		if err != nil {
			return nil, err
		}
		userInfo = &vo.UserDto{
			Role: roleInfo,
		}
	}
	if data.OnlyUnread {
		dataRes, err = s.GetRoomsChatByUserForAdminOnlyUnread(ctx, vo.GetRoomsChatByUserReq{UserID: userInfo.Role.Slug})
		if err != nil {
			return nil, err
		}
	} else {
		dataRes, err = s.GetRoomsChatByUser(ctx, vo.GetRoomsChatByUserReq{UserID: userInfo.Role.Slug})
		if err != nil {
			return nil, err
		}
	}
	// get last message by room id
	wg := sync.WaitGroup{}
	lenDataRes := len(dataRes)
	for i := 0; i < lenDataRes; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			lastMessage, err := s.messageRepo.GetLastMessageByRoomID(dataRes[index].ID)
			if err != nil {
				return
			}
			dataRes[index].LastMessage = lastMessage
		}(i)
	}
	wg.Wait()
	return dataRes, nil
}

func (s *chatInfoImplService) GetDetailParticipantChatByRoomChat(ctx context.Context, roomChatID string, key string) (vo.GetDetailParticipantChatByRoomChatReq, error) {
	// get room chat by id
	roomChat, err := s.chatRoomRepo.GetChatRoomByID(ctx, roomChatID)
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
				user, err := user.UserService().GetUserByID(ctx, participant, key)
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
				role, err := user.UserService().GetRoleBySlug(ctx, participant, key)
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

func (s *chatInfoImplService) GetTotalMessageNew(ctx context.Context, data vo.GetTotalMessageNewReq) (vo.GetTotalMessageNewRes, error) {
	cacheKey := fmt.Sprintf(cacheKeyMessageNew, data.UserID)
	cacheValue, err := redis.RedisService().Get(ctx, cacheKey)
	if err == nil && cacheValue != "" {
		data := map[string]int{}
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			totalMessageNew := 0
			for _, messageNew := range data {
				totalMessageNew += messageNew
			}
			return vo.GetTotalMessageNewRes{
				TotalMessageNew: totalMessageNew,
			}, nil
		}
	}
	// get from database
	chatRoomsUser, err := s.chatRoomUserRepo.GetChatRoomUserByUserID(data.UserID, false, "")
	if err != nil {
		return vo.GetTotalMessageNewRes{}, err
	}
	totalMessageNew := 0
	for _, chatRoomUser := range *chatRoomsUser {
		totalMessageNew += chatRoomUser.MessageNewCount
	}
	return vo.GetTotalMessageNewRes{
		TotalMessageNew: totalMessageNew,
	}, nil
}

func (s *chatInfoImplService) GetTotalMessageNewForAdmin(ctx context.Context, data vo.GetTotalMessageNewReq, key string) (vo.GetTotalMessageNewRes, error) {
	user, err := user.UserService().GetUserByID(ctx, data.UserID, key)
	if err != nil {
		return vo.GetTotalMessageNewRes{}, err
	}
	data.UserID = user.Role.Slug
	return s.GetTotalMessageNew(ctx, data)
}

func (s *chatInfoImplService) GetNewMessagesFromPoint(ctx context.Context, req vo.GetNewMessagesFromPointReq) (vo.GetMessagesByRoomChatRes, error) {
	if req.Order == "" {
		req.Order = vo.OrderPre
	}

	if req.Limit == 0 {
		req.Limit = 10
	}

	if req.Limit > 100 {
		req.Limit = 100
	}

	messages, err := s.messageRepo.GetNewMessagesFromPoint(req.RoomChatID, req.Point, string(req.Order), req.Limit)
	if err != nil {
		return vo.GetMessagesByRoomChatRes{}, err
	}
	return vo.GetMessagesByRoomChatRes{
		Messages: messages,
		Total:    len(messages),
	}, nil
}
func (s *chatInfoImplService) getInfoParticipantMessage(ctx context.Context, participantID string, key string) (vo.Participant, error) {
	if _, err := uuid.Parse(participantID); err == nil {
		// get user by id
		user, err := user.UserService().GetUserByID(ctx, participantID, key)
		if err != nil {
			return vo.Participant{}, err
		}
		return vo.Participant{
			UserID: user.ID.String(),
			Name:   user.FirstName + " " + user.LastName,
			Avatar: user.Avatar,
			Role:   user.Role.Name,
		}, nil
	} else {
		role, err := user.UserService().GetRoleBySlug(ctx, participantID, key)
		if err != nil {
			return vo.Participant{}, err
		}
		return vo.Participant{
			UserID: role.Slug,
			Name:   role.Name,
			Role:   role.Slug,
			Avatar: role.Logo,
		}, nil
	}
}
func (s *chatInfoImplService) GetMessageById(ctx context.Context, messageID string, key string) (vo.GetMessageByIdReq, error) {
	message, err := s.messageRepo.GetMessageById(messageID)
	if err != nil {
		return vo.GetMessageByIdReq{}, err
	}
	participant, err := s.getInfoParticipantMessage(ctx, message.SenderID, key)
	if err != nil {
		return vo.GetMessageByIdReq{}, err
	}
	return vo.GetMessageByIdReq{
		ID:                 message.ID,
		RoomID:             message.RoomID,
		SenderID:           message.SenderID,
		SenderInfo:         &participant,
		Content:            message.Content,
		Type:               message.Type,
		ParticipantsReaded: message.ParticipantsReaded,
		CreatedAt:          message.CreatedAt,
		UpdatedAt:          message.UpdatedAt,
		Timestamp:          message.Timestamp,
	}, nil
}
