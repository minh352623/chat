package vo

import "time"

type GetRoomsChatByUserReq struct {
	UserID string `json:"userID" binding:"omitempty" swaggerignore:"true"`
}

type GetMessagesByRoomChatReq struct {
	UserID          string    `form:"user_id" binding:"omitempty" swaggerignore:"true"`
	RoomChatID      string    `form:"room_chat_id" binding:"omitempty" swaggerignore:"true"`
	Limit           int       `form:"limit" binding:"required" default:"10"`
	LastTimeMessage time.Time `form:"last_time_message" binding:"omitempty"`
}

type SendMessageReq struct {
	RoomChatID  string `json:"room_chat_id" binding:"required"`
	Message     string `json:"message" binding:"required"`
	TypeMessage string `json:"type_message" binding:"required"`
	UserID      string `json:"user_id" binding:"omitempty" swaggerignore:"true"`
}

type SendMessageByAdminReq struct {
	RoomChatID  string `json:"room_chat_id" binding:"required"`
	Message     string `json:"message" binding:"required"`
	UserID      string `json:"user_id" binding:"omitempty" swaggerignore:"true"`
	TypeMessage string `json:"type_message" binding:"required"`
}
