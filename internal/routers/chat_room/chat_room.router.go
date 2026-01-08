package chatroom

import (
	chatrooms "ecom/internal/controller/chat_rooms"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ChatRoomRouter struct{}

func (ur *ChatRoomRouter) InitChatRoomRouter(Router *gin.RouterGroup) {
	chatRoomsRouterBasic := Router.Group("chat-rooms")
	{
		chatRoomsRouterBasic.GET("/:id", chatrooms.ChatRooms.GetChatRoomByID)
	}
	chatRoomsRouterBearer := Router.Group("chat-rooms")
	chatRoomsRouterBearer.Use(middlewares.JwtAuthMiddleware())
	{
		chatRoomsRouterBasic.POST("", chatrooms.ChatRooms.CreateChatRoom)
		chatRoomsRouterBearer.GET("/participants", chatrooms.ChatRooms.GetChatRoomByParticipants)
		chatRoomsRouterBearer.GET("/detail-participant/:id", chatrooms.ChatRooms.GetDetailParticipantChatByRoomChat)
		chatRoomsRouterBearer.GET("/admin", chatrooms.ChatRooms.GetChatRoomsByAdmin)
		chatRoomsRouterBearer.GET("/check-last-seen-room", chatrooms.ChatRooms.CheckLastSeenRoom)
		chatRoomsRouterBearer.GET("/check-last-seen-room-admin", chatrooms.ChatRooms.CheckLastSeenRoomAdmin)
	}

	chatRoomsRouterInternal := Router.Group("chat-rooms/internal")
	chatRoomsRouterInternal.Use(middlewares.BasicAuthMiddleware())
	{
		chatRoomsRouterInternal.POST("/get-or-create", chatrooms.ChatRooms.GetOrCreateChatRoom)

	}
}
