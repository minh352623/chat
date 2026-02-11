package playlists

import (
	"ecom/internal/controller/playlists"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type PlaylistRouter struct{}

func (pr *PlaylistRouter) InitPlaylistRouter(Router *gin.RouterGroup) {
	publicPlaylistRouter := Router.Group("playlists")
	publicPlaylistRouter.Use(middlewares.JwtAuthMiddleware(false))
	{
		publicPlaylistRouter.GET("", playlists.Playlist.GetPlaylistsWithCursor)
		publicPlaylistRouter.GET("/:id/videos/detail", playlists.Playlist.GetPlaylistVideosDetailForUser)
		publicPlaylistRouter.GET("/:id", playlists.Playlist.GetPlaylistByID)
		publicPlaylistRouter.GET("/:id/videos", playlists.Playlist.GetPlaylistVideos)
	}

	// Dashboard routes
	dashboardPlaylistRouter := Router.Group("playlists/dashboard")
	dashboardPlaylistRouter.Use(middlewares.JWTAuth())
	{
		dashboardPlaylistRouter.POST("", middlewares.RequirePermission("playlist.create"), playlists.Playlist.CreatePlaylist)
		dashboardPlaylistRouter.PUT("/:id", playlists.Playlist.UpdatePlaylist)
		dashboardPlaylistRouter.DELETE("/:id", middlewares.RequirePermission("playlist.delete"), playlists.Playlist.DeletePlaylist)
		dashboardPlaylistRouter.GET("/my", playlists.Playlist.GetMyPlaylists)

		// Video management
		dashboardPlaylistRouter.POST("/:id/videos", playlists.Playlist.AddVideoToPlaylist)
		dashboardPlaylistRouter.DELETE("/:id/videos/:videoId", playlists.Playlist.RemoveVideoFromPlaylist)
		dashboardPlaylistRouter.PUT("/:id/videos/:videoId/position", playlists.Playlist.UpdateVideoPosition)
		dashboardPlaylistRouter.POST("/videos/batch", playlists.Playlist.BatchAddVideosToPlaylist)
		dashboardPlaylistRouter.DELETE("/:id/videos/batch", playlists.Playlist.BatchRemoveVideosFromPlaylist)
		dashboardPlaylistRouter.PUT("/:id/videos/reorder", playlists.Playlist.ReorderPlaylistVideos)

		dashboardPlaylistRouter.GET("", middlewares.RequirePermission("playlist.list"), playlists.Playlist.GetPlaylistsWithPagination)
		dashboardPlaylistRouter.GET("/stats", playlists.Playlist.GetDashboardStats)
		dashboardPlaylistRouter.GET("/:id/stats", playlists.Playlist.GetPlaylistStats)
		dashboardPlaylistRouter.GET("/video/:playlistVideoId", playlists.Playlist.GetReelDetailByPlaylistVideoID)
		dashboardPlaylistRouter.GET("/:id/videos/detail", middlewares.RequirePermission("playlist.list"), playlists.Playlist.GetPlaylistVideosDetail)

		dashboardPlaylistRouter.POST("/:id/merge-platforms", playlists.Playlist.MergePlatforms)
	}
}
