package chat

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	IChatInfo interface {
		GetRoomsChatByUser(ctx context.Context, data vo.GetRoomsChatByUserReq) ([]vo.GetRoomsChatByUserRes, error)
		GetRoomsChatByUserForAdmin(ctx context.Context, data vo.GetRoomsChatByUserReq, key string) ([]vo.GetRoomsChatByUserRes, error)
		GetTotalMessageNew(ctx context.Context, data vo.GetTotalMessageNewReq) (vo.GetTotalMessageNewRes, error)
		GetTotalMessageNewForAdmin(ctx context.Context, data vo.GetTotalMessageNewReq, key string) (vo.GetTotalMessageNewRes, error)
		GetMessagesByRoomChat(ctx context.Context, data vo.GetMessagesByRoomChatReq) (vo.GetMessagesByRoomChatRes, error)
		GetDetailParticipantChatByRoomChat(ctx context.Context, roomChatID string, key string) (vo.GetDetailParticipantChatByRoomChatReq, error)
		GetNewMessagesFromPoint(ctx context.Context, req vo.GetNewMessagesFromPointReq) (vo.GetMessagesByRoomChatRes, error)
		GetMessageById(ctx context.Context, messageID string, key string) (vo.GetMessageByIdReq, error)
	}
	IChanHandle interface {
		CheckLastSeenRoom(ctx context.Context, data vo.CheckLastSeenRoomReq) error
		CheckLastSeenRoomAdmin(ctx context.Context, data vo.CheckLastSeenRoomReq, key string) error
		CreateChatRoom(ctx context.Context, data model.ChatRoom) (model.ChatRoom, error)
		SendMessage(ctx context.Context, data vo.SendMessageReq) error
		HandleMessage(ctx context.Context, data vo.SendMessageReq) error
		SendMessageByAdmin(ctx context.Context, data vo.SendMessageByAdminReq, key string) error
		SendMessageByAdminAuto(ctx context.Context, data vo.SendMessageByAdminAutoReq, key string) error
		UnsendMessage(ctx context.Context, messageID string, userID string, apiKey string) error
	}
	IChatRoomUserService interface {
		CreateChatRoomUser(ctx context.Context, roomID string, userID string, apiKey string) error
		GetNumberOfMessageNew(ctx context.Context, roomID string, userID string, apiKey string) (int, error)
		UpdateMessageNewCount(ctx context.Context, roomID string, userID string, messageNewCount int, apiKey string) error
		GetOrCreateChatRoom(ctx context.Context, data vo.GetOrCreateChatRoomReq) (model.ChatRoom, error)
	}
)

var (
	localChatInfo            IChatInfo
	localChatHandle          IChanHandle
	localChatRoomUserService IChatRoomUserService
)

func InitChatInfo(chatInfo IChatInfo) {
	localChatInfo = chatInfo
}

func ChatInfo() IChatInfo {
	if localChatInfo == nil {
		panic("ChatInfo not initialized")
	}
	return localChatInfo
}

func InitChatHandle(chatHandle IChanHandle) {
	localChatHandle = chatHandle
}

func ChatHandle() IChanHandle {
	if localChatHandle == nil {
		panic("ChatHandle not initialized")
	}
	return localChatHandle
}

func InitChatRoomUserService(chatRoomUserService IChatRoomUserService) {
	localChatRoomUserService = chatRoomUserService
}

func ChatRoomUserService() IChatRoomUserService {
	if localChatRoomUserService == nil {
		panic("ChatRoomUserService not initialized")
	}
	return localChatRoomUserService
}
