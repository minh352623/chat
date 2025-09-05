package social

import (
	"ecom/internal/controller/comment"
	"ecom/internal/controller/post"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type SocialRouterGroup struct {
	PostRouterGroup
	CommentRouterGroup
}

// InitSocialRoutes initializes all social-related routes
func (s *SocialRouterGroup) InitSocialRoutes(Router *gin.RouterGroup, postController *post.PostController, commentController *comment.CommentController) {
	socialRouter := Router.Group("")

	s.PostRouterGroup.InitPostRoutes(socialRouter, postController)

	s.CommentRouterGroup.InitCommentRoutes(socialRouter, commentController)

}

// PostRouterGroup handles post-related routes
type PostRouterGroup struct{}

// InitPostRoutes initializes post-related routes
func (p *PostRouterGroup) InitPostRoutes(Router *gin.RouterGroup, controller *post.PostController) {
	postRouter := Router.Group("posts")
	postRouter.GET("/:id/post-with-comments", controller.GetPostWithComments)
	postRouter.GET("/:id", controller.GetPost)

	authRouter := postRouter.Group("")
	authRouter.Use(middlewares.JwtAuthMiddleware())
	{
		authRouter.GET("", controller.ListPosts)
		authRouter.POST("", controller.CreatePost)
		authRouter.PUT("/:id", controller.UpdatePost)
		authRouter.DELETE("/:id", controller.DeletePost)
		authRouter.POST("/:id/like", controller.LikePost)
		authRouter.POST("/:id/unlike", controller.UnlikePost)
		authRouter.GET("/:id/comments", controller.GetPostComments)
	}
}

// CommentRouterGroup handles comment-related routes
type CommentRouterGroup struct{}

// InitCommentRoutes initializes comment-related routes
func (c *CommentRouterGroup) InitCommentRoutes(Router *gin.RouterGroup, controller *comment.CommentController) {
	commentRouter := Router.Group("/comments")
	{
		commentRouter.GET("/:id", controller.GetComment)

		authRouter := commentRouter.Group("")
		authRouter.Use(middlewares.JwtAuthMiddleware())
		{
			authRouter.POST("", controller.CreateComment)
			authRouter.PUT("/:id", controller.UpdateComment)
			authRouter.DELETE("/:id", controller.DeleteComment)
			authRouter.POST("/:id/like", controller.LikeComment)
			authRouter.POST("/:id/unlike", controller.UnlikeComment)
			authRouter.GET("/post/:id", controller.ListCommentsByPostID)
			authRouter.PUT("/pin-comment/:id", controller.PinComment)
			authRouter.PUT("/unpin-comment/:id", controller.UnpinComment)
		}
	}
}
