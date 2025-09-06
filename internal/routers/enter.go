package routers

import (
	chatroom "ecom/internal/routers/chat_room"
	"ecom/internal/routers/contacts"
	"ecom/internal/routers/messages"
	"ecom/internal/routers/social"
)

type RouterGroup struct {
	ChatRoomRouterGroup chatroom.ChatRoomRouterGroup
	MessagesRouterGroup messages.MessagesRouterGroup
	ContactsRouterGroup contacts.ContactsRouterGroup
	SocialRouterGroup   social.SocialRouterGroup
}

var RouterGroupApp = new(RouterGroup)
