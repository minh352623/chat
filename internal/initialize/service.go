package initialize

import (
	"ecom/global"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/service/chat/impl"
	"ecom/internal/service/nats"
	natsImpl "ecom/internal/service/nats/impl"
	"ecom/internal/service/notification"
	notificationImpl "ecom/internal/service/notification/impl"
	"ecom/internal/service/user"
	userImpl "ecom/internal/service/user/impl"
)

func InitServiceInterface() {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	messageRepo := repo.NewMessageRepository(db)
	chat.InitChatInfo(impl.NewChatInfoImplService(chatRoomRepo, messageRepo))
	chat.InitChatHandle(impl.NewChatHandleImpl(messageRepo, chatRoomRepo))
	notification.InitNotificationHandler(notificationImpl.NewNotificationHandlerImpl())
	nats.InitNatsService(natsImpl.NewNatsImpl())
	user.InitUserService(userImpl.NewUserImplService())
}
