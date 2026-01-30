package mapper

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/user"

	"github.com/google/uuid"
)

type IPlaylistMapper interface {
	BuildPlaylistResponse(ctx context.Context, playlist model.Playlist, userID string, apiKey string, userService user.IUserService) (*model.PlaylistResponse, error)
	BuildPlaylistVideoResponse(ctx context.Context, video model.PlaylistVideo, apiKey string) (*model.PlaylistVideoResponse, error)
}

type playlistMapper struct{}

func NewPlaylistMapper() IPlaylistMapper {
	return &playlistMapper{}
}

func (m *playlistMapper) BuildPlaylistResponse(ctx context.Context, playlist model.Playlist, userID string, apiKey string, userService user.IUserService) (*model.PlaylistResponse, error) {
	response := &model.PlaylistResponse{
		ID:          playlist.ID,
		Name:        playlist.Name,
		Description: playlist.Description,
		CreatedBy:   playlist.CreatedBy,
		Status:      playlist.Status,
		Visibility:  playlist.Visibility,
		Thumbnail:   playlist.Thumbnail,
		VideoCount:  playlist.VideoCount,
		TotalViews:  playlist.TotalViews,
		TotalLikes:  playlist.TotalLikes,
		Tags:        playlist.Tags,
		CreatedAt:   playlist.CreatedAt,
		UpdatedAt:   playlist.UpdatedAt,
		UpdatedBy:   playlist.UpdatedBy,
	}

	// Get creator info if apiKey is provided
	if apiKey != "" && playlist.CreatedBy != "" {
		if creatorUUID, err := uuid.Parse(playlist.CreatedBy); err == nil {
			if creator, err := userService.GetUserByID(ctx, creatorUUID.String(), apiKey); err == nil {
				response.Creator = &model.AuthorBaseInfoDto{
					ID:        creator.ID,
					Email:     creator.Email,
					FirstName: creator.FirstName,
					LastName:  creator.LastName,
					Avatar:    creator.Avatar,
				}
			}
		}
	}

	return response, nil
}

func (m *playlistMapper) BuildPlaylistVideoResponse(ctx context.Context, video model.PlaylistVideo, apiKey string) (*model.PlaylistVideoResponse, error) {
	response := &model.PlaylistVideoResponse{
		ID:             video.ID,
		PlaylistID:     video.PlaylistID,
		VideoID:        video.VideoID,
		VideoTitle:     video.VideoTitle,
		VideoThumbnail: video.VideoThumbnail,
		VideoDuration:  video.VideoDuration,
		Position:       video.Position,
		AddedBy:        video.AddedBy,
		AddedAt:        video.AddedAt,
	}

	// Get full video info if apiKey is provided
	if apiKey != "" {
		// This would integrate with the reel service
		// videoInfo, err := reels.ReelInfoService().GetReelByID(ctx, video.VideoID, "", apiKey, userInfo)
		// if err == nil {
		//     response.Video = videoInfo
		// }
	}

	return response, nil
}
