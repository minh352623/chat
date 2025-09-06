package routers

import (
	chatroom "ecom/internal/routers/chat_room"
	"ecom/internal/routers/comment"
	"ecom/internal/routers/contacts"
	"ecom/internal/routers/logs"
	"ecom/internal/routers/messages"
	"ecom/internal/routers/post"
)

type RouterGroup struct {
	ChatRoomRouterGroup chatroom.ChatRoomRouterGroup
	MessagesRouterGroup messages.MessagesRouterGroup
	ContactsRouterGroup contacts.ContactsRouterGroup
	LogsRouterGroup     logs.LogsRouterGroup
	PostRouterGroup     post.PostRouterGroup
	CommentRouterGroup  comment.CommentRouterGroup
}

var RouterGroupApp = new(RouterGroup)
