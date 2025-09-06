package comment

import (
	"ecom/internal/controller/comment"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type CommentRouter struct{}

func (cr *CommentRouter) InitCommentRouter(Router *gin.RouterGroup) {
	commentRouter := Router.Group("comments")
	{
		commentRouter.GET("/:id", comment.Comment.GetComment)
	}

	authRouter := Router.Group("comments")
	authRouter.Use(middlewares.JwtAuthMiddleware())
	{
		authRouter.POST("", comment.Comment.CreateComment)
		authRouter.PUT("/:id", comment.Comment.UpdateComment)
		authRouter.DELETE("/:id", comment.Comment.DeleteComment)
		authRouter.POST("/:id/like", comment.Comment.LikeComment)
		authRouter.POST("/:id/unlike", comment.Comment.UnlikeComment)
		authRouter.GET("/post/:id", comment.Comment.ListCommentsByPostID)
		authRouter.PUT("/pin-comment/:id", comment.Comment.PinComment)
		authRouter.PUT("/unpin-comment/:id", comment.Comment.UnpinComment)
	}
}
