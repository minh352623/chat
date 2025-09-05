package routers

import (
	chatroom "ecom/internal/routers/chat_room"
	"ecom/internal/routers/contacts"
	"ecom/internal/routers/logs"
	"ecom/internal/routers/messages"
)

type RouterGroup struct {
	ChatRoomRouterGroup chatroom.ChatRoomRouterGroup
	MessagesRouterGroup messages.MessagesRouterGroup
	ContactsRouterGroup contacts.ContactsRouterGroup
	LogsRouterGroup     logs.LogsRouterGroup
}

var RouterGroupApp = new(RouterGroup)
