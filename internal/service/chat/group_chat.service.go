package chat

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type IGroupChatService interface {
	// Room management
	CreateGroupRoom(ctx context.Context, req vo.CreateGroupRoomReq) (*model.ChatRoom, error)
	GetGroupRoom(ctx context.Context, roomID string) (*model.ChatRoom, error)
	UpdateRoomSettings(ctx context.Context, roomID string, userID string, joinMode int, messagePermission int) error
	GetMyGroupRooms(ctx context.Context, userID string, apiKey string) ([]*model.ChatRoom, error)

	// Invite management
	GenerateInviteLink(ctx context.Context, roomID string, userID string, maxUses int, expiresInDays int) (*model.ChatRoomInvite, string, error)
	GetInvitesByRoom(ctx context.Context, roomID string, userID string) ([]*model.ChatRoomInvite, error)
	DisableInvite(ctx context.Context, inviteCode string, userID string) error

	// Join flow
	JoinByInviteCode(ctx context.Context, inviteCode string, userID string, apiKey string) (*model.ChatRoom, string, error)

	// Member management
	GetPendingMembers(ctx context.Context, roomID string, userID string) ([]*model.ChatRoomUser, error)
	ApproveMember(ctx context.Context, roomID string, ownerID string, memberID string) error
	RejectMember(ctx context.Context, roomID string, ownerID string, memberID string) error
	KickMember(ctx context.Context, roomID string, ownerID string, memberID string) error
	LeaveRoom(ctx context.Context, roomID string, userID string) error

	// Permission check
	CanUserSendMessage(ctx context.Context, roomID string, userID string) (bool, error)
}

var localGroupChatService IGroupChatService

func InitGroupChatService(service IGroupChatService) {
	localGroupChatService = service
}

func GroupChatService() IGroupChatService {
	if localGroupChatService == nil {
		panic("GroupChatService not initialized")
	}
	return localGroupChatService
}
