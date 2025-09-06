package initialize

import (
	"ecom/docs"
	"ecom/global"
	"ecom/internal/controller/comment"
	social2 "ecom/internal/controller/post"
	"ecom/internal/routers"
	"ecom/internal/service/social"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter() *gin.Engine {
	var r *gin.Engine
	docs.SwaggerInfo.Title = "Swagger Chat"
	docs.SwaggerInfo.Description = "This is a sample server Chat."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.BasePath = "/api/v1"
	if global.Config.Server.Mode == "dev" {
		gin.SetMode((gin.DebugMode))
		gin.ForceConsoleColor()
		r = gin.Default()
	} else {
		gin.SetMode((gin.ReleaseMode))
		r = gin.New()
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// middleware
	chatRoomRouter := routers.RouterGroupApp.ChatRoomRouterGroup
	messagesRouter := routers.RouterGroupApp.MessagesRouterGroup
	contactsRouter := routers.RouterGroupApp.ContactsRouterGroup
	socialRouter := routers.RouterGroupApp.SocialRouterGroup
	MainGroup := r.Group("api/v1")
	{
		MainGroup.GET("checkStatus", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{"message": "ok"})
		})
	}
	{
		chatRoomRouter.InitChatRoomRouter(MainGroup)
		messagesRouter.InitMessagesRouter(MainGroup)
		contactsRouter.InitContactsRouter(MainGroup)

		postController := social2.NewPostController(social.GetPostService())
		commentController := comment.NewCommentController(social.GetCommentService())
		socialRouter.InitSocialRoutes(MainGroup, postController, commentController)
	}

	return r
}
