package vo

import (
	"ecom/internal/model"
	"time"
)

type GetRoomsChatByUserReq struct {
	UserID     string `form:"user_id" binding:"omitempty" swaggerignore:"true"`
	OnlyUnread bool   `form:"only_unread" binding:"omitempty"`
	ApiKey     string `form:"api_key" binding:"required"`
}
type GetTotalMessageNewReq struct {
	UserID string `json:"user_id" binding:"omitempty" swaggerignore:"true"`
}

type GetTotalMessageNewRes struct {
	TotalMessageNew int `json:"total_message_new" binding:"omitempty"`
}
type GetRoomsChatByUserRes struct {
	ID              string         `json:"id" bson:"_id" binding:"omitempty"`
	Name            string         `json:"name" bson:"name" binding:"required"`
	Logo            string         `json:"logo" bson:"logo" binding:"omitempty"`
	ApiKey          string         `json:"api_key" bson:"api_key" binding:"omitempty"`
	Participants    []string       `json:"participants" bson:"participants" binding:"required"`
	CreatedAt       time.Time      `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt       time.Time      `json:"updated_at" bson:"updated_at" binding:"omitempty"`
	MessageNewCount int            `json:"message_new_count" bson:"message_new_count" binding:"omitempty"`
	LastMessage     *model.Message `json:"last_message" bson:"last_message" binding:"omitempty"`
}

type ChatRoomResponse struct {
	ID              string         `json:"id" bson:"_id" binding:"omitempty"`
	Name            string         `json:"name" bson:"name" binding:"required"`
	Logo            string         `json:"logo" bson:"logo" binding:"omitempty"`
	ApiKey          string         `json:"api_key" bson:"api_key" binding:"omitempty"`
	Participants    []string       `json:"participants" bson:"participants" binding:"required"`
	CreatedAt       time.Time      `json:"created_at" bson:"created_at" binding:"omitempty"`
	UpdatedAt       time.Time      `json:"updated_at" bson:"updated_at" binding:"omitempty"`
	MessageNewCount int            `json:"message_new_count" bson:"message_new_count" binding:"omitempty"`
	LastMessage     *model.Message `json:"last_message" bson:"last_message" binding:"omitempty"`
	Description     string         `json:"description" bson:"description" binding:"omitempty"`
	// Group room specific fields
	RoomType          int    `json:"room_type" bson:"room_type" binding:"omitempty"`
	JoinMode          int    `json:"join_mode" bson:"join_mode" binding:"omitempty"`
	MessagePermission int    `json:"message_permission" bson:"message_permission" binding:"omitempty"`
	OwnerID           string `json:"owner_id" bson:"owner_id" binding:"omitempty"`
	InviteLink        string `json:"invite_link" bson:"invite_link" binding:"omitempty"`
}

type GetMessagesByRoomChatReq struct {
	UserID          string    `form:"user_id" binding:"omitempty" swaggerignore:"true"`
	RoomChatID      string    `form:"room_chat_id" binding:"omitempty" swaggerignore:"true"`
	Limit           int       `form:"limit" binding:"required" default:"10"`
	LastTimeMessage time.Time `form:"last_time_message" binding:"omitempty"`
}
type GetMessagesByRoomChatRes struct {
	Messages []*model.Message `json:"messages" binding:"required"`
	Total    int              `json:"total" binding:"required"`
}
type SendMessageReq struct {
	RoomChatID  string `json:"room_chat_id" binding:"required"`
	Message     string `json:"message" binding:"required"`
	Key         string `json:"key" binding:"omitempty"`
	TypeMessage string `json:"type_message" binding:"required"`
	Description string `json:"description" binding:"omitempty"`
	UserID      string `json:"user_id" binding:"omitempty" swaggerignore:"true"`
}

type SendMessageByAdminReq struct {
	RoomChatID  string `json:"room_chat_id" binding:"required"`
	Message     string `json:"message" binding:"required"`
	Key         string `json:"key" binding:"omitempty"`
	UserID      string `json:"user_id" binding:"omitempty" swaggerignore:"true"`
	TypeMessage string `json:"type_message" binding:"required"`
}
type SendMessageByAdminAutoReq struct {
	RoomChatID  string `json:"room_chat_id" binding:"required"`
	Message     string `json:"message" binding:"required"`
	Description string `json:"description" binding:"omitempty"`
	Key         string `json:"key" binding:"omitempty"`
	UserID      string `json:"user_id" binding:"required"`
	TypeMessage string `json:"type_message" binding:"required"`
}
type GetDetailParticipantChatByRoomChatReq struct {
	Participants []Participant `json:"participants" binding:"required"`
}
type Participant struct {
	UserID string `json:"user_id" binding:"omitempty"`
	Role   string `json:"role" binding:"omitempty"`
	Avatar string `json:"avatar" binding:"omitempty"`
	Name   string `json:"name" binding:"omitempty"`
}

type CheckLastSeenRoomReq struct {
	RoomChatID string `form:"room_chat_id" binding:"required"`
	UserID     string `form:"user_id" binding:"omitempty" swaggerignore:"true"`
	IsInRoom   bool   `form:"is_in_room" binding:"omitempty"`
	ApiKey     string `form:"api_key" binding:"required"`
}

type Order string

const (
	OrderPre  Order = "pre"
	OrderNext Order = "next"
)

type GetNewMessagesFromPointReq struct {
	RoomChatID string    `form:"room_chat_id" binding:"required"`
	Point      time.Time `form:"point" binding:"required"`
	Order      Order     `form:"order" binding:"omitempty" default:"pre"`
	Limit      int       `form:"limit" binding:"omitempty" default:"10"`
}

type GetMessageByIdReq struct {
	ID                 string       `json:"id" bson:"_id"`
	RoomID             string       `json:"room_id" bson:"room_id"`
	SenderID           string       `json:"sender_id" bson:"sender_id"`
	SenderInfo         *Participant `json:"sender_info" bson:"sender_info"`
	Content            string       `json:"content" bson:"content"`
	Type               string       `json:"type" bson:"type"`
	ParticipantsReaded []string     `json:"participants_readed" bson:"participants_readed"`
	CreatedAt          time.Time    `json:"created_at" bson:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at" bson:"updated_at"`
	Timestamp          time.Time    `json:"timestamp" bson:"timestamp"`
}

type GetOrCreateChatRoomReq struct {
	Participants []string `json:"participants" binding:"required"`
	Name         string   `json:"name" binding:"omitempty"`
	Logo         string   `json:"logo" binding:"omitempty"`
	ApiKey       string   `json:"api_key" binding:"omitempty"`
}

// Group Chat VOs

type CreateGroupRoomReq struct {
	Name              string `json:"name" binding:"required"`
	Logo              string `json:"logo" binding:"omitempty"`
	ApiKey            string `json:"api_key" binding:"omitempty" swaggerignore:"true"`
	JoinMode          int    `json:"join_mode" binding:"omitempty"`          // 0=Auto, 1=Approval
	MessagePermission int    `json:"message_permission" binding:"omitempty"` // 0=All, 1=OwnerOnly
	OwnerID           string `json:"owner_id" binding:"omitempty" swaggerignore:"true"`
}

type CreateGroupRoomRes struct {
	Room       *model.ChatRoom `json:"room"`
	InviteLink string          `json:"invite_link"`
	InviteCode string          `json:"invite_code"`
}

type UpdateRoomSettingsReq struct {
	Name              string `json:"name" binding:"omitempty"`
	Logo              string `json:"logo" binding:"omitempty"`
	JoinMode          int    `json:"join_mode" binding:"omitempty"`
	MessagePermission int    `json:"message_permission" binding:"omitempty"`
}

type GenerateInviteLinkReq struct {
	MaxUses       int `json:"max_uses" binding:"omitempty"`        // 0 = unlimited
	ExpiresInDays int `json:"expires_in_days" binding:"omitempty"` // 0 = never expire
}

type GenerateInviteLinkRes struct {
	InviteCode string                `json:"invite_code"`
	InviteLink string                `json:"invite_link"`
	Invite     *model.ChatRoomInvite `json:"invite"`
}

type JoinByInviteCodeRes struct {
	Room    *model.ChatRoom `json:"room"`
	Status  string          `json:"status"` // "joined" or "pending"
	Message string          `json:"message"`
}

type GroupRoomMemberRes struct {
	UserID   string    `json:"user_id"`
	Role     int       `json:"role"`
	Status   int       `json:"status"`
	JoinedAt time.Time `json:"joined_at"`
	Name     string    `json:"name,omitempty"`
	Avatar   string    `json:"avatar,omitempty"`
}

type ApproveMemberReq struct {
	MemberID string `json:"member_id" binding:"required"`
}

type AssignOwnerReq struct {
	NewOwnerID string `json:"new_owner_id" binding:"required"`
}

type GetGroupRoomRes struct {
	Room         *model.ChatRoom       `json:"room"`
	Members      []*GroupRoomMemberRes `json:"members"`
	PendingCount int                   `json:"pending_count"`
	IsOwner      bool                  `json:"is_owner"`
	UserRole     int                   `json:"user_role"`
}
