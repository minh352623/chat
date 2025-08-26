package chatroom

import (
	chatrooms "ecom/internal/controller/chat_rooms"

	"github.com/gin-gonic/gin"
)

type ChatRoomRouter struct{}

func (ur *ChatRoomRouter) InitChatRoomRouter(Router *gin.RouterGroup) {
	chatRoomsRouterBasic := Router.Group("chat-rooms")
	{
		chatRoomsRouterBasic.POST("", chatrooms.ChatRooms.CreateChatRoom)
		chatRoomsRouterBasic.GET("/:id", chatrooms.ChatRooms.GetChatRoomByID)
		chatRoomsRouterBasic.GET("/participants", chatrooms.ChatRooms.GetChatRoomByParticipants)
	}
}
