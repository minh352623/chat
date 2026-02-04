package messages

import (
	"ecom/internal/controller/messages"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type MessagesRouter struct{}

func (ur *MessagesRouter) InitMessagesRouter(Router *gin.RouterGroup) {
	messagesRouterBasic := Router.Group("messages")
	{
		messagesRouterBasic.POST("", messages.Messages.CreateMessage)
	}

	messagesRouterBearer := Router.Group("messages")
	messagesRouterBearer.Use(middlewares.JwtAuthMiddleware())
	{
		messagesRouterBearer.GET("/room/:room_id", messages.Messages.GetMessagesByRoomID)
		messagesRouterBearer.POST("/send", messages.Messages.SendMessage)
		messagesRouterBearer.POST("/send-by-admin", messages.Messages.SendMessageByAdmin)
		messagesRouterBearer.GET("/total-message-new", messages.Messages.GetTotalMessageNew)
		messagesRouterBearer.GET("/total-message-new-admin", messages.Messages.GetTotalMessageNewForAdmin)
		messagesRouterBearer.GET("/new-messages-from-point", messages.Messages.GetNewMessagesFromPoint)
		messagesRouterBearer.GET("/:message_id/detail", messages.Messages.GetMessageById)
		messagesRouterBearer.POST("/:message_id/unsend", messages.Messages.UnsendMessage)
	}

	messagesRouterBasicAuto := Router.Group("messages")
	messagesRouterBasicAuto.Use(middlewares.BasicAuthMiddleware())
	{
		messagesRouterBasicAuto.POST("/send-by-admin-auto", messages.Messages.SendMessageByAdminAuto)
	}
}
