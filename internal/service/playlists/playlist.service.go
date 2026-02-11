package playlists

import (
	"context"
	"ecom/internal/model"
)

type (
	IPlaylistService interface {
		// Playlist CRUD operations
		CreatePlaylist(ctx context.Context, userInfo *model.JwtPayloadKc, args model.CreatePlaylistArgs) (*model.PlaylistResponse, error)
		GetPlaylistByID(ctx context.Context, playlistID string, userID *string, apiKey string) (*model.PlaylistResponse, error)
		UpdatePlaylist(ctx context.Context, playlistID string, userInfo *model.JwtPayloadKc, args model.UpdatePlaylistArgs) (*model.PlaylistWithVideos, error)
		DeletePlaylist(ctx context.Context, playlistID string, userInfo *model.JwtPayloadKc) error

		// Playlist listing
		GetPlaylistsWithPagination(ctx context.Context, params model.PlaylistPaginationParams, userID *string, apiKey string) (*model.PlaylistPaginationResponse, error)
		GetPlaylistsWithCursor(ctx context.Context, params model.PlaylistCursorParams, userID *string, apiKey string) (*model.PlaylistCursorResponse, error)
		GetMyPlaylists(ctx context.Context, userID string, params model.PlaylistCursorParams) (*model.PlaylistCursorResponse, error)

		// Playlist video management
		AddVideoToPlaylist(ctx context.Context, playlistID string, userID string, args model.AddVideoToPlaylistArgs) (*model.PlaylistVideoResponse, error)
		RemoveVideoFromPlaylist(ctx context.Context, playlistID string, userID string, args model.RemoveVideoFromPlaylistArgs) error
		UpdateVideoPosition(ctx context.Context, playlistID string, userID string, args model.UpdateVideoPositionArgs) error
		GetPlaylistVideos(ctx context.Context, playlistID string, params model.PlaylistVideosPaginationParams, userID *string, apiKey string) (*model.PlaylistVideosPaginationResponse, error)
		GetPlaylistVideosDetail(ctx context.Context, playlistID string, userID string) (*model.PlaylistWithVideos, error)
		GetPlaylistVideosWithCursor(ctx context.Context, playlistID string, params model.PlaylistVideosCursorParams, userID string, apiKey string) (*model.PlaylistVideosCursorResponse, error)

		// Batch operations
		BatchAddVideosToPlaylist(ctx context.Context, playlistID string, userID string, args model.BatchAddVideosToPlaylistArgs) ([]model.PlaylistVideoResponse, error)
		BatchRemoveVideosFromPlaylist(ctx context.Context, playlistID string, userID string, args model.BatchRemoveVideosFromPlaylistArgs) error
		ReorderPlaylistVideos(ctx context.Context, playlistID string, userID string, args model.ReorderPlaylistVideosArgs) error

		// Stats and analytics
		GetPlaylistStats(ctx context.Context, playlistID string) (*model.PlaylistStats, error)
		GetDashboardStats(ctx context.Context) (*model.DashboardPlaylistStats, error)
		IncrementPlaylistViews(ctx context.Context, playlistID string) error
		IncrementPlaylistLikes(ctx context.Context, playlistID string) error

		// Helper methods
		GetPlaylistsByVideoID(ctx context.Context, videoID string, userID *string, apiKey string) ([]model.PlaylistResponse, error)
		ValidateVideoForPlaylist(ctx context.Context, videoID string) (*model.ReelResponse, error)
		GetPlaylistVideoByID(ctx context.Context, playlistVideoID string) (*model.PlaylistVideo, error)
		GetReelDetailForDashboard(ctx context.Context, videoID string) (*model.ReelResponse, error)

		MergePlaylists(ctx context.Context, userID string, playlistID string) (*model.PlaylistWithVideos, error)
	}
)

var (
	localPlaylistService IPlaylistService
)

func InitPlaylistService(playlistService IPlaylistService) {
	localPlaylistService = playlistService
}

func PlaylistService() IPlaylistService {
	if localPlaylistService == nil {
		panic("PlaylistService not initialized")
	}
	return localPlaylistService
}
