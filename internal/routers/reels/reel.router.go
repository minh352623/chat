package reels

import (
	"ecom/internal/controller/reels"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ReelRouter struct{}

func (pr *ReelRouter) InitReelRouter(Router *gin.RouterGroup) {
	reelRouter := Router.Group("reels")
	reelRouter.Use(middlewares.JwtAuthMiddleware())
	{
		//reelRouter.GET("/:id/post-with-comments", post.Post.GetPostWithComments)
		reelRouter.GET("", reels.Reels.Lists)
		reelRouter.POST("", reels.Reels.CreateReel)
		reelRouter.POST("/approved-status", reels.Reels.ApprovedReelStatus)
		reelRouter.GET("/:id", reels.Reels.GetReelByID)
		reelRouter.PUT("/:id", reels.Reels.UpdateReel)
		reelRouter.DELETE("/:id", reels.Reels.DeleteReel)
		//reelRouter.PUT("/:id", post.Post.UpdatePost)
		//reelRouter.DELETE("/:id", post.Post.DeletePost)
		//reelRouter.POST("/:id/like", post.Post.LikePost)
		//reelRouter.POST("/:id/unlike", post.Post.UnlikePost)
		//reelRouter.GET("/:id/comments", post.Post.GetPostComments)
		//reelRouter.GET("/admin", post.Post.ListPostsByAdmin)
		//reelRouter.GET("/:id/tree-nodes/comments", post.Post.GetPostCommentsByTreeNodes)
		//reelRouter.GET("/:id/reacts", post.Post.GetUserReactsToPost)
	}
}
