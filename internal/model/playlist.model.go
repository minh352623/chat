package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PlaylistStatus string

const (
	PlaylistStatusActive   PlaylistStatus = "active"
	PlaylistStatusInactive PlaylistStatus = "inactive"
	PlaylistStatusDeleted  PlaylistStatus = "deleted"
	PlaylistStatusPrivate  PlaylistStatus = "private"
	PlaylistStatusPublic   PlaylistStatus = "public"
)

type PlaylistVisibility string

const (
	PlaylistVisibilityPublic   PlaylistVisibility = "public"
	PlaylistVisibilityPrivate  PlaylistVisibility = "private"
	PlaylistVisibilityUnlisted PlaylistVisibility = "unlisted"
)

type Playlist struct {
	ID          bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name" binding:"required,min=1,max=100"`
	Description string             `bson:"description" json:"description" binding:"max=500"`
	CreatedBy   string             `bson:"created_by" json:"created_by" binding:"required"`
	Status      PlaylistStatus     `bson:"status" json:"status" binding:"oneof=active inactive deleted"`
	Visibility  PlaylistVisibility `bson:"visibility" json:"visibility" binding:"oneof=public private unlisted"`
	Thumbnail   string             `bson:"thumbnail,omitempty" json:"thumbnail,omitempty"`
	VideoCount  int                `bson:"video_count" json:"video_count"`
	TotalViews  int64              `bson:"total_views" json:"total_views"`
	TotalLikes  int64              `bson:"total_likes" json:"total_likes"`
	Tags        []string           `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
	UpdatedBy   *string            `bson:"updated_by,omitempty" json:"updated_by,omitempty"`
}

type PlaylistVideo struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PlaylistID     bson.ObjectID `bson:"playlist_id" json:"playlist_id"`
	VideoID        string        `bson:"video_id" json:"video_id" binding:"required"`
	VideoTitle     string        `bson:"video_title" json:"video_title"`
	VideoThumbnail string        `bson:"video_thumbnail,omitempty" json:"video_thumbnail,omitempty"`
	VideoDuration  *int          `bson:"video_duration,omitempty" json:"video_duration,omitempty"`
	Position       int           `bson:"position" json:"position"`
	AddedBy        string        `bson:"added_by" json:"added_by"`
	AddedAt        time.Time     `bson:"added_at" json:"added_at"`
}

type PlaylistResponse struct {
	ID          bson.ObjectID      `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	CreatedBy   string             `json:"created_by"`
	Status      PlaylistStatus     `json:"status"`
	Visibility  PlaylistVisibility `json:"visibility"`
	Thumbnail   string             `json:"thumbnail"`
	VideoCount  int                `json:"video_count"`
	TotalViews  int64              `json:"total_views"`
	TotalLikes  int64              `json:"total_likes"`
	Tags        []string           `json:"tags"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	UpdatedBy   *string            `json:"updated_by,omitempty"`
	Creator     *AuthorBaseInfoDto `json:"creator,omitempty"`
	Videos      []PlaylistVideo    `json:"videos,omitempty"`
}

type PlaylistVideoResponse struct {
	ID             bson.ObjectID `json:"id"`
	PlaylistID     bson.ObjectID `json:"playlist_id"`
	VideoID        string        `json:"video_id"`
	VideoTitle     string        `json:"video_title"`
	VideoThumbnail string        `json:"video_thumbnail,omitempty"`
	VideoDuration  *int          `json:"video_duration,omitempty"`
	Position       int           `json:"position"`
	AddedBy        string        `json:"added_by"`
	AddedAt        time.Time     `json:"added_at"`
	Video          *ReelResponse `json:"video,omitempty"`
}

type CreatePlaylistArgs struct {
	Name        string   `json:"name" binding:"required,min=1,max=100"`
	Description string   `json:"description" binding:"max=500"`
	Thumbnail   string   `json:"thumbnail,omitempty"`
	VideoIDs    []string `json:"video_ids"`
}

type UpdatePlaylistArgs struct {
	Name              *string  `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	Description       *string  `json:"description,omitempty" binding:"omitempty,max=500"`
	Thumbnail         *string  `json:"thumbnail,omitempty"`
	VideoIDs          []string `json:"video_ids"`
	IsMergedPlatforms *bool    `json:"is_merged_platforms" binding:"omitempty"`
}

type AddVideoToPlaylistArgs struct {
	VideoID  string `json:"video_id" binding:"required"`
	Position *int   `json:"position,omitempty"`
}

type RemoveVideoFromPlaylistArgs struct {
	VideoID string `json:"video_id" binding:"required"`
}

type UpdateVideoPositionArgs struct {
	VideoID  string `json:"video_id" binding:"required"`
	Position int    `json:"position" binding:"required,min=0"`
}

type PlaylistPaginationParams struct {
	Page       *int                `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize   *int                `form:"page_size" json:"page_size" binding:"omitempty" default:"10"`
	Status     *PlaylistStatus     `form:"status" json:"status,omitempty"`
	Visibility *PlaylistVisibility `form:"visibility" json:"visibility,omitempty"`
	CreatedBy  *string             `form:"created_by" json:"created_by,omitempty"`
	Search     *string             `form:"search" json:"search,omitempty"`
	Sort       *string             `form:"sort" json:"sort,omitempty"`
	Tags       []string            `form:"tags" json:"tags,omitempty"`
}

type PlaylistCursorParams struct {
	Cursor     *string             `form:"cursor" json:"cursor,omitempty"`
	Limit      *int                `form:"limit" json:"limit,omitempty"`
	Status     *PlaylistStatus     `form:"status" json:"status,omitempty"`
	Visibility *PlaylistVisibility `form:"visibility" json:"visibility,omitempty"`
	Search     *string             `form:"search" json:"search,omitempty"`
	Sort       *string             `form:"sort" json:"sort,omitempty"`
	Sorted     *string             `form:"sorted" json:"sorted,omitempty"`
	Tags       []string            `form:"tags" json:"tags,omitempty"`
}

type PlaylistPaginationResponse struct {
	Playlists  []PlaylistResponse `json:"playlists"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

type PlaylistCursorResponse struct {
	Playlists  []PlaylistResponse `json:"playlists"`
	Total      int64              `json:"total"`
	HasNext    bool               `json:"has_next"`
	NextCursor *string            `json:"next_cursor"`
	Limit      int                `json:"limit"`
}

type PlaylistVideosPaginationParams struct {
	Page     *int `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize *int `form:"page_size" json:"page_size" binding:"omitempty" default:"20"`
	Sort     *int `form:"sort" json:"sort,omitempty"` // 1 for ASC, -1 for DESC
}

type PlaylistVideosPaginationResponse struct {
	Videos     []PlaylistVideoResponse `json:"videos"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
}

type PlaylistVideosCursorParams struct {
	Cursor *string `form:"cursor" json:"cursor,omitempty"`
	Limit  *int    `form:"limit" json:"limit,omitempty"`
}

type PlaylistVideosCursorResponse struct {
	Playlist   Playlist                `json:"playlist"`
	Videos     []PlaylistVideoResponse `json:"videos"`
	Total      int64                   `json:"total"`
	HasNext    bool                    `json:"has_next"`
	NextCursor *string                 `json:"next_cursor,omitempty"`
	Limit      int                     `json:"limit"`
}

type PlaylistStats struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PlaylistID   bson.ObjectID `bson:"playlist_id" json:"playlist_id"`
	VideoCount   int64         `bson:"video_count" json:"video_count"`
	TotalViews   int64         `bson:"total_views" json:"total_views"`
	TotalLikes   int64         `bson:"total_likes" json:"total_likes"`
	LastViewedAt *time.Time    `bson:"last_viewed_at,omitempty" json:"last_viewed_at,omitempty"`
	LastLikedAt  *time.Time    `bson:"last_liked_at,omitempty" json:"last_liked_at,omitempty"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

type UpdatePlaylistStatsArgs struct {
	Views *int64 `json:"views,omitempty"`
	Likes *int64 `json:"likes,omitempty"`
}

type PlaylistWithVideos struct {
	Playlist Playlist                `json:"playlist"`
	Videos   []PlaylistVideoResponse `json:"videos"`
	Stats    *PlaylistStats          `json:"stats,omitempty"`
	Creator  *AuthorBaseInfoDto      `json:"creator,omitempty"`
}

type DashboardPlaylistStats struct {
	TotalPlaylists        int64 `json:"total_playlists"`
	ActivePlaylists       int64 `json:"active_playlists"`
	PublicPlaylists       int64 `json:"public_playlists"`
	PrivatePlaylists      int64 `json:"private_playlists"`
	TotalVideos           int64 `json:"total_videos"`
	TotalViews            int64 `json:"total_views"`
	TotalLikes            int64 `json:"total_likes"`
	PlaylistsCreatedToday int64 `json:"playlists_created_today"`
}

type PlaylistCursorInfo struct {
	ID        bson.ObjectID `json:"id"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type BatchAddVideosToPlaylistsArgs struct {
	VideoIDs    []string `json:"video_ids" binding:"required,min=1,max=50"`
	PlaylistIDs []string `json:"playlist_ids" binding:"required,min=1,max=50"`
}

type BatchAddVideosToPlaylistArgs struct {
	VideoIDs []string `json:"video_ids" binding:"required,min=1,max=50"`
}

// BatchAddVideosResult represents the result for each playlist in batch operation
type BatchAddVideosResult struct {
	Videos  []PlaylistVideoResponse `json:"videos"`
	Success bool                    `json:"success"`
	Error   string                  `json:"error,omitempty"`
}

type BatchRemoveVideosFromPlaylistArgs struct {
	VideoIDs []string `json:"video_ids" binding:"required,min=1,max=50"`
}

type ReorderPlaylistVideosArgs struct {
	VideoPositions []UpdateVideoPositionArgs `json:"video_positions" binding:"required,min=1,max=50"`
}
