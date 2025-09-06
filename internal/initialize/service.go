package initialize

import (
	"ecom/global"
	"ecom/internal/repo"
	"ecom/internal/service/channel"
	channelImpl "ecom/internal/service/channel/impl"
	"ecom/internal/service/chat"
	"ecom/internal/service/chat/impl"
	"ecom/internal/service/nats"
	natsImpl "ecom/internal/service/nats/impl"
	"ecom/internal/service/notification"
	notificationImpl "ecom/internal/service/notification/impl"
	"ecom/internal/service/redis"
	redisImpl "ecom/internal/service/redis/impl"
	"ecom/internal/service/social"
	socialImpl "ecom/internal/service/social/impl"
	"ecom/internal/service/user"
	userImpl "ecom/internal/service/user/impl"
)

func InitServiceInterface() {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	redis.InitRedisService(redisImpl.NewRedisServiceImpl(global.Rdb))
	chatRoomRepo := repo.NewChatRoomRepository(db)
	channelRepo := repo.NewChannelRepository(db)
	messageRepo := repo.NewMessageRepository(db)
	chatRoomUserRepo := repo.NewChatRoomUserRepository(db)
	chat.InitChatInfo(impl.NewChatInfoImplService(chatRoomRepo, messageRepo, chatRoomUserRepo))
	chat.InitChatHandle(impl.NewChatHandleImpl(messageRepo, chatRoomRepo))
	chat.InitChatRoomUserService(impl.NewChatRoomUserImplService(chatRoomUserRepo))
	notification.InitNotificationHandler(notificationImpl.NewNotificationHandlerImpl())
	nats.InitNatsService(natsImpl.NewNatsImpl())
	user.InitUserService(userImpl.NewUserImplService())
	channel.InitChannelService(channelImpl.NewChannelImplService(channelRepo))

	// Initialize social services
	commentRepo := repo.NewCommentRepo(db)
	postRepo := repo.NewPostRepo(db, commentRepo)

	social.InitPostService(socialImpl.NewPostService(postRepo, commentRepo))
	social.InitCommentService(socialImpl.NewCommentService(commentRepo, postRepo))
}
