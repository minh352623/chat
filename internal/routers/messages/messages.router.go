package messages

import (
	"ecom/internal/controller/messages"

	"github.com/gin-gonic/gin"
)

type MessagesRouter struct{}

func (ur *MessagesRouter) InitMessagesRouter(Router *gin.RouterGroup) {
	messagesRouterBasic := Router.Group("messages")
	{
		messagesRouterBasic.POST("", messages.Messages.CreateMessage)
		messagesRouterBasic.GET("/room/:room_id", messages.Messages.GetMessagesByRoomID)
	}
}
