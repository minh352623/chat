package routers

import (
	chatroom "ecom/internal/routers/chat_room"
	"ecom/internal/routers/messages"
)

type RouterGroup struct {
	ChatRoomRouterGroup chatroom.ChatRoomRouterGroup
	MessagesRouterGroup messages.MessagesRouterGroup
}

var RouterGroupApp = new(RouterGroup)
