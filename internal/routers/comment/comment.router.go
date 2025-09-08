package comment

import (
	"ecom/internal/controller/comment"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type CommentRouter struct{}

func (cr *CommentRouter) InitCommentRouter(Router *gin.RouterGroup) {
	commentRouter := Router.Group("comments")
	commentRouter.Use(middlewares.JwtAuthMiddleware())
	{
		commentRouter.GET("/:id", comment.Comment.GetComment)
		commentRouter.POST("", comment.Comment.CreateComment)
		commentRouter.PUT("/:id", comment.Comment.UpdateComment)
		commentRouter.DELETE("/:id", comment.Comment.DeleteComment)
		commentRouter.POST("/:id/like", comment.Comment.LikeComment)
		commentRouter.POST("/:id/unlike", comment.Comment.UnlikeComment)
		commentRouter.GET("/post/:id", comment.Comment.ListCommentsByPostID)
		commentRouter.GET("/post/:id/pinned", comment.Comment.GetPinnedCommentByPostID)
		commentRouter.PUT("/pin-comment/:id", comment.Comment.PinComment)
		commentRouter.PUT("/unpin-comment/:id", comment.Comment.UnpinComment)
	}
}
