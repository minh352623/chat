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
		commentRouter.GET("/replies", comment.Comment.GetRepliesByParentAndReplyToWithCursor)
		commentRouter.GET("/by-ids", comment.Comment.GetCommentsByIDsWithCursor)
		commentRouter.POST("", comment.Comment.CreateComment)
		commentRouter.PUT("/:id", comment.Comment.UpdateComment)
		commentRouter.DELETE("/:id", comment.Comment.DeleteComment)
		commentRouter.POST("/:id/like", comment.Comment.LikeComment)
		commentRouter.POST("/:id/unlike", comment.Comment.UnlikeComment)
		commentRouter.GET("/post/:id", comment.Comment.ListCommentsByPostID)
		commentRouter.GET("/post/:id/pinned", comment.Comment.GetPinnedCommentByPostID)
		commentRouter.POST("/:id/pin-comment", comment.Comment.PinComment)
		commentRouter.POST("/:id/unpin-comment", comment.Comment.UnpinComment)
		commentRouter.POST("/tree", comment.Comment.CreateCommentTree)
		commentRouter.GET("/tree/post/:id", comment.Comment.GetCommentTreeByPostID)
		commentRouter.POST("/tree-nodes", comment.Comment.CreateCommentWithTreeNodes)
		commentRouter.POST("/notifications/read", comment.Comment.MarkCommentNotificationAsRead)
		commentRouter.POST("/:id/notifications/read-all", comment.Comment.MarkAllCommentNotificationsAsRead)
	}
}
