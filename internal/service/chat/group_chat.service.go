package chat

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type IGroupChatService interface {
	// Room management
	CreateGroupRoom(ctx context.Context, req vo.CreateGroupRoomReq) (*model.ChatRoom, error)
	GetGroupRoom(ctx context.Context, roomID string, userID string, apiKey string) (*vo.GetGroupRoomRes, error)
	UpdateRoomSettings(ctx context.Context, roomID string, userID string, joinMode int, messagePermission int, apiKey string) error
	GetMyGroupRooms(ctx context.Context, userID string, apiKey string) ([]*model.ChatRoom, error)
	SearchGroupRooms(ctx context.Context, query string, userID string, apiKey string) ([]*model.ChatRoom, error)

	// Invite management
	GenerateInviteLink(ctx context.Context, roomID string, userID string, maxUses int, expiresInDays int, apiKey string) (*model.ChatRoomInvite, string, error)
	GetInvitesByRoom(ctx context.Context, roomID string, userID string, apiKey string) ([]*model.ChatRoomInvite, error)
	DisableInvite(ctx context.Context, inviteCode string, userID string, apiKey string) error

	// Join flow
	JoinByInviteCode(ctx context.Context, inviteCode string, userID string, apiKey string) (*model.ChatRoom, string, error)
	JoinGroup(ctx context.Context, roomID string, userID string, apiKey string) (*model.ChatRoom, string, error)

	// Member management
	GetPendingMembers(ctx context.Context, roomID string, userID string, apiKey string) ([]*model.ChatRoomUser, error)
	ApproveMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error
	RejectMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error
	KickMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error
	LeaveRoom(ctx context.Context, roomID string, userID string, apiKey string) error
	AssignOwner(ctx context.Context, roomID string, currentOwnerID string, newOwnerID string, apiKey string) error

	// Permission check
	CanUserSendMessage(ctx context.Context, roomID string, userID string, apiKey string) (bool, error)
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
