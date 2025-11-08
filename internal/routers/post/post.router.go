package post

import (
	"ecom/internal/controller/post"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type PostRouter struct{}

func (pr *PostRouter) InitPostRouter(Router *gin.RouterGroup) {
	postRouter := Router.Group("posts")
	postRouter.Use(middlewares.JwtAuthMiddleware())
	{
		postRouter.GET("/:id/post-with-comments", post.Post.GetPostWithComments)
		postRouter.GET("", post.Post.ListPosts)
		postRouter.POST("", post.Post.CreatePost)
		postRouter.GET("/:id", post.Post.GetPost)
		postRouter.PUT("/:id", post.Post.UpdatePost)
		postRouter.DELETE("/:id", post.Post.DeletePost)
		postRouter.POST("/:id/like", post.Post.LikePost)
		postRouter.POST("/:id/unlike", post.Post.UnlikePost)
		postRouter.GET("/:id/comments", post.Post.GetPostComments)
		postRouter.GET("/admin", post.Post.ListPostsByAdmin)
		postRouter.GET("/:id/tree-nodes/comments", post.Post.GetPostCommentsByTreeNodes)
		postRouter.GET("/:id/reacts", post.Post.GetUserReactsToPost)
	}
}
