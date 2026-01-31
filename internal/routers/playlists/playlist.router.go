package playlists

import (
	"ecom/internal/controller/playlists"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type PlaylistRouter struct{}

func (pr *PlaylistRouter) InitPlaylistRouter(Router *gin.RouterGroup) {
	publicPlaylistRouter := Router.Group("playlists")
	publicPlaylistRouter.Use(middlewares.JwtAuthMiddleware())
	{
		publicPlaylistRouter.GET("", playlists.Playlist.GetPlaylistsWithCursor)
		publicPlaylistRouter.GET("/:id", playlists.Playlist.GetPlaylistByID)
		publicPlaylistRouter.GET("/:id/videos", playlists.Playlist.GetPlaylistVideos)
	}

	// Protected routes - require JWT authentication
	protectedPlaylistRouter := Router.Group("playlists/dashboard")
	protectedPlaylistRouter.Use(middlewares.JWTAuth())
	{
		protectedPlaylistRouter.POST("", playlists.Playlist.CreatePlaylist)
		protectedPlaylistRouter.PUT("/:id", playlists.Playlist.UpdatePlaylist)
		protectedPlaylistRouter.DELETE("/:id", playlists.Playlist.DeletePlaylist)
		protectedPlaylistRouter.GET("/my", playlists.Playlist.GetMyPlaylists)

		// Video management
		protectedPlaylistRouter.POST("/:id/videos", playlists.Playlist.AddVideoToPlaylist)
		protectedPlaylistRouter.DELETE("/:id/videos/:videoId", playlists.Playlist.RemoveVideoFromPlaylist)
		protectedPlaylistRouter.PUT("/:id/videos/:videoId/position", playlists.Playlist.UpdateVideoPosition)
		protectedPlaylistRouter.POST("/videos/batch", playlists.Playlist.BatchAddVideosToPlaylist)
		protectedPlaylistRouter.DELETE("/:id/videos/batch", playlists.Playlist.BatchRemoveVideosFromPlaylist)
		protectedPlaylistRouter.PUT("/:id/videos/reorder", playlists.Playlist.ReorderPlaylistVideos)
	}

	// Dashboard routes
	dashboardPlaylistRouter := Router.Group("playlists/dashboard")
	dashboardPlaylistRouter.Use(middlewares.JWTAuth())
	{
		dashboardPlaylistRouter.GET("", playlists.Playlist.GetPlaylistsWithPagination)
		dashboardPlaylistRouter.GET("/stats", playlists.Playlist.GetDashboardStats)
		dashboardPlaylistRouter.GET("/:id/stats", playlists.Playlist.GetPlaylistStats)
		dashboardPlaylistRouter.GET("/video/:playlistVideoId", playlists.Playlist.GetReelDetailByPlaylistVideoID)
		dashboardPlaylistRouter.GET("/:id/videos/detail", playlists.Playlist.GetPlaylistVideosDetail)
	}
}
