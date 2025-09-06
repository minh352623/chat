package post

import (
	"ecom/internal/controller/post"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type PostRouter struct{}

func (pr *PostRouter) InitPostRouter(Router *gin.RouterGroup) {
	postRouter := Router.Group("posts")
	{
		postRouter.GET("/:id/post-with-comments", post.Post.GetPostWithComments)
		postRouter.GET("/:id", post.Post.GetPost)
	}

	authRouter := postRouter.Group("posts")
	authRouter.Use(middlewares.JwtAuthMiddleware())
	{
		authRouter.GET("", post.Post.ListPosts)
		authRouter.POST("", post.Post.CreatePost)
		authRouter.PUT("/:id", post.Post.UpdatePost)
		authRouter.DELETE("/:id", post.Post.DeletePost)
		authRouter.POST("/:id/like", post.Post.LikePost)
		authRouter.POST("/:id/unlike", post.Post.UnlikePost)
		authRouter.GET("/:id/comments", post.Post.GetPostComments)
	}
}
