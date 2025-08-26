package vo

import "time"

type GetRoomsChatByUserReq struct {
	UserID string `json:"userID" binding:"omitempty" swaggerignore:"true"`
}

type GetMessagesByRoomChatReq struct {
	UserID          string    `form:"userID" binding:"omitempty" swaggerignore:"true"`
	RoomChatID      string    `form:"roomChatID" binding:"omitempty" swaggerignore:"true"`
	Limit           int       `form:"limit" binding:"required" default:"10"`
	LastTimeMessage time.Time `form:"lastTimeMessage" binding:"omitempty"`
}
