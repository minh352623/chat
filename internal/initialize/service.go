package initialize

import (
	"ecom/global"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/chat/impl"
	"ecom/internal/service/notification"
	notificationImpl "ecom/internal/service/notification/impl"
)

func InitServiceInterface() {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	messageRepo := repo.NewMessageRepository(db)
	chat.InitChatInfo(impl.NewChatInfoImplService(chatRoomRepo, messageRepo))
	chat.InitChatHandle(impl.NewChatHandleImpl())
	notification.InitNotificationHandler(notificationImpl.NewNotificationHandlerImpl())
}
