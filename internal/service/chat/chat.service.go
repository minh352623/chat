package chat

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	IChatInfo interface {
		GetRoomsChatByUser(ctx context.Context, data vo.GetRoomsChatByUserReq) (*[]model.ChatRoom, error)
		GetRoomsChatByUserForAdmin(ctx context.Context, data vo.GetRoomsChatByUserReq) (*[]model.ChatRoom, error)
		GetMessagesByRoomChat(ctx context.Context, data vo.GetMessagesByRoomChatReq) ([]*model.Message, error)
		GetDetailParticipantChatByRoomChat(ctx context.Context, roomChatID string) (vo.GetDetailParticipantChatByRoomChatReq, error)
	}
	IChanHandle interface {
		SendMessage(ctx context.Context, data vo.SendMessageReq) error
		HandleMessage(ctx context.Context, data vo.SendMessageReq) error
		SendMessageByAdmin(ctx context.Context, data vo.SendMessageByAdminReq) error
	}
)

var (
	localChatInfo   IChatInfo
	localChatHandle IChanHandle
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
