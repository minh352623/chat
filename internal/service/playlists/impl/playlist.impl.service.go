package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/mapper"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/logs"
	"ecom/internal/service/playlists"
	"ecom/internal/service/r2"
	"ecom/internal/service/r2/dtos"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/pkg/pagination"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	// Default pagination values
	DefaultPage          = 1
	DefaultPageSize      = 10
	DefaultLimit         = 20
	DefaultVideoPageSize = 20

	// Sort orders
	SortOrderDESC = -1
	SortOrderASC  = 1

	// File extensions
	JPGExtension  = ".jpg"
	PNGExtension  = ".png"
	WEBPExtension = ".webp"

	// Image MIME types
	JPEGPrefix = "image/jpeg"
	PNGPrefix  = "image/png"
	WEBPPrefix = "image/webp"

	// Thumbnail patterns
	ThumbnailKeyPattern = "playlist-thumbnail-%s-%d"
	ThumbnailDirPattern = "playlist-thumbnails-%s"

	// MongoDB field names
	FieldName        = "name"
	FieldDescription = "description"
	FieldThumbnail   = "thumbnail"
	FieldVideoCount  = "video_count"
	FieldUpdatedBy   = "updated_by"
	FieldCreatedAt   = "created_at"
	FieldUpdatedAt   = "updated_at"
	FieldPosition    = "position"
	FieldTotalViews  = "total_views"
	FieldTotalLikes  = "total_likes"
	FieldStatus      = "status"
	FieldVisibility  = "visibility"
	FieldCreatedBy   = "created_by"
)

type playlistImplService struct {
	playlistRepo   repo.IPlaylistRepository
	userService    user.IUserService
	playlistMapper mapper.IPlaylistMapper
	logger         *slog.Logger
}

func NewPlaylistImplService(
	playlistRepo repo.IPlaylistRepository,
	userService user.IUserService,
	playlistMapper mapper.IPlaylistMapper,
	logger *slog.Logger,
) playlists.IPlaylistService {
	return &playlistImplService{
		playlistRepo:   playlistRepo,
		userService:    userService,
		playlistMapper: playlistMapper,
		logger:         logger,
	}
}

func (ps *playlistImplService) MergePlaylists(ctx context.Context, userID string, playlistID string) (*model.PlaylistWithVideos, error) {
	// Guard clause: validate input
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if playlistID == "" {
		return nil, fmt.Errorf("playlist ID cannot be empty")
	}

	// Use errgroup for concurrent operations
	g, gCtx := errgroup.WithContext(ctx)

	var (
		appsInfo     []types.ApplicationDto
		playlistData *model.PlaylistWithVideos
	)

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				ps.logger.Error("panic in getting application info", "error", r)
			}
		}()
		var err error
		_, appsInfo, err = application.ApplicationInfo().GetApplicationInfo(gCtx, &types.GetAcademicYearWithPaginationParams{})
		if err != nil {
			return fmt.Errorf("failed to get application info: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				ps.logger.Error("panic in getting playlist videos detail", "error", r)
			}
		}()
		var err error
		playlistData, err = playlists.PlaylistService().GetPlaylistVideosDetail(gCtx, playlistID, userID)
		if err != nil {
			return fmt.Errorf("failed to get playlist videos detail: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to fetch playlist data: %w", err)
	}

	platforms := make([]string, 0, len(playlistData.Videos))
	reelIds := make([]string, 0, len(playlistData.Videos))

	for _, videoData := range playlistData.Videos {
		reelIds = append(reelIds, videoData.VideoID)
		if videoData.Video.Platforms != nil && len(videoData.Video.Platforms) > 0 {
			platforms = append(platforms, videoData.Video.Platforms...)
		}
	}

	var mergePlatforms []string
	if len(platforms) > 0 {
		mergePlatforms = reels.ReelHandlerService().GetApiKeyFromReelTags(appsInfo, platforms)
	}

	mappedAppsInfo := make(map[string]string, len(appsInfo))
	for _, appInfo := range appsInfo {
		if _, ok := mappedAppsInfo[appInfo.Slug]; !ok {
			mappedAppsInfo[appInfo.Slug] = appInfo.Slug
		}
	}

	if len(mergePlatforms) > 0 {
		err := reels.ReelDashboardHandlerService().MergeReelPlatformsByIDs(ctx, reelIds, mergePlatforms)
		if err != nil {
			return nil, fmt.Errorf("failed to merge reel platforms: %w", err)
		}

		for idx := range playlistData.Videos {
			playlistData.Videos[idx].Video.Platforms = mergePlatforms
		}
	}

	return playlistData, nil
}

// CreatePlaylist creates a new playlist
func (ps *playlistImplService) CreatePlaylist(ctx context.Context, userInfo *model.JwtPayloadKc, args model.CreatePlaylistArgs) (*model.PlaylistResponse, error) {
	// Guard clause: validate input
	if userInfo == nil {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if args.Name == "" {
		return nil, fmt.Errorf("playlist name cannot be empty")
	}

	userID := userInfo.Sub.String()
	before := make(map[string]interface{})
	after := make(map[string]interface{})
	playlist := model.Playlist{
		Name:        args.Name,
		Description: args.Description,
		CreatedBy:   userID,
		Status:      model.PlaylistStatusActive,
		Visibility:  model.PlaylistVisibilityPublic,
		ID:          bson.NewObjectID(),
	}

	// Use errgroup for concurrent video validation
	g, gCtx := errgroup.WithContext(ctx)
	listReels := make([]model.ReelResponse, len(args.VideoIDs))
	mu := sync.Mutex{}

	for i, videoID := range args.VideoIDs {
		vidID := videoID // Create local copy for goroutine
		idx := i
		g.Go(func() error {
			defer func() {
				if r := recover(); r != nil {
					ps.logger.Error("panic in video validation", "videoID", vidID, "error", r)
				}
			}()
			reelResponse, err := ps.ValidateVideoForPlaylist(gCtx, vidID)
			logEntry := utils.CreateLogEntryFromReel(*userInfo, model.LogActionCreatePlaylist, &reelResponse.ReelBaseInfo, model.LogStatusSuccess, nil)
			if err != nil {
				errStr := err.Error()
				logEntry = utils.CreateLogEntryFromReel(*userInfo, model.LogActionCreatePlaylist, &reelResponse.ReelBaseInfo, model.LogStatusFailed, &errStr)
				if _, ok := before["items"]; !ok {
					before["items"] = []interface{}{logEntry.Before}
				} else {
					before["items"] = append(before["items"].([]interface{}), logEntry.Before)
				}
				logEntry.After.(map[string]interface{})["playlist_id"] = playlist.ID.Hex()
				if _, ok := after["items"]; !ok {
					after["items"] = []interface{}{logEntry.After}
				} else {
					after["items"] = append(after["items"].([]interface{}), logEntry.After)
				}
				return fmt.Errorf("failed to validate video %s: %w", vidID, err)
			}
			if _, ok := before["items"]; !ok {
				before["items"] = []interface{}{logEntry.Before}
			} else {
				before["items"] = append(before["items"].([]interface{}), logEntry.Before)
			}
			logEntry.After.(map[string]interface{})["playlist_id"] = playlist.ID.Hex()
			if _, ok := after["items"]; !ok {
				after["items"] = []interface{}{logEntry.After}
			} else {
				after["items"] = append(after["items"].([]interface{}), logEntry.After)
			}
			mu.Lock()
			listReels[idx] = *reelResponse
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		ps.logger.Error("failed to validate videos for playlist", "userID", userID, "error", err)
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionCreatePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for approve reels batch", zap.Error(err))
		}
		return nil, fmt.Errorf("video validation failed: %w", err)
	}

	if args.Thumbnail != "" {
		playlist.VideoCount = len(listReels)

		// Handle thumbnail upload
		uploadResponses, err := ps.handleThumbnailUpload(ctx, playlist.ID.Hex(), args.Thumbnail)

		if err != nil || uploadResponses == nil || len(*uploadResponses) == 0 {
			ps.logger.Error("failed to handle thumbnail upload", "playlistID", playlist.ID.Hex(), "error", err)
			return nil, fmt.Errorf("failed to handle thumbnail upload: %w", err)
		}

		playlist.Thumbnail = (*uploadResponses)[0].Url
	} else {
		playlist.Thumbnail = listReels[0].Thumbnail.URL
	}

	createdPlaylist, err := ps.playlistRepo.CreatePlaylist(ctx, playlist)
	if err != nil {
		ps.logger.Error("failed to create playlist", "userID", userID, "error", err)
		return nil, fmt.Errorf("failed to create playlist: %w", err)
	}

	_, err = ps.BatchAddVideosToNewPlaylist(ctx, playlist.ID.Hex(), userID, listReels)
	if err != nil {
		ps.logger.Error("failed to batch add videos to new playlist", "playlistID", createdPlaylist.ID.Hex(), "error", err)
		if deleteErr := ps.DeletePlaylist(ctx, createdPlaylist.ID.Hex(), userInfo); deleteErr != nil {
			ps.logger.Error("failed to cleanup playlist after video addition failure", "playlistID", createdPlaylist.ID.Hex(), "error", deleteErr)
		}
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionCreatePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for approve reels batch", zap.Error(err))
		}
		return nil, fmt.Errorf("failed to add videos to playlist: %w", err)
	}

	if err := logs.LogService().CreateLog(ctx, model.Log{
		Before: before,
		After:  after,
		Action: model.LogActionCreatePlaylist,
		Status: model.LogStatusSuccess,
		Email:  userInfo.Email,
		Who:    userInfo.Sub.String(),
	}); err != nil {
		global.Logger.Error("Failed to create log entry for approve reels batch", zap.Error(err))
	}

	return ps.playlistMapper.BuildPlaylistResponse(ctx, createdPlaylist, userID, "", ps.userService)
}

// GetPlaylistByID retrieves a playlist by ID
func (ps *playlistImplService) GetPlaylistByID(ctx context.Context, playlistID string, userID *string, apiKey string) (*model.PlaylistResponse, error) {
	// Guard clause: validate input
	if playlistID == "" {
		return nil, fmt.Errorf("playlist ID cannot be empty")
	}

	playlist, err := ps.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return nil, fmt.Errorf("playlist not found")
		}
		ps.logger.Error("failed to get playlist by ID", "playlistID", playlistID, "error", err)
		return nil, fmt.Errorf("failed to get playlist: %w", err)
	}

	if !ps.canAccessPlaylist(&playlist, userID) {
		return nil, fmt.Errorf("access denied to playlist")
	}

	userIDStr := ""
	if userID != nil {
		userIDStr = *userID
	}

	return ps.playlistMapper.BuildPlaylistResponse(ctx, playlist, userIDStr, apiKey, ps.userService)
}

// Helper method to handle thumbnail upload
func (ps *playlistImplService) handleThumbnailUpload(ctx context.Context, playlistID string, thumbnail string) (*[]dtos.UploadResponse, error) {
	if thumbnail == "" {
		return nil, fmt.Errorf("thumbnail cannot be empty")
	}

	if !strings.HasPrefix(thumbnail, "data:image/") {
		return nil, fmt.Errorf("invalid thumbnail format")
	}

	// Handle base64 image upload
	thumbnailKey := fmt.Sprintf(ThumbnailKeyPattern, playlistID, time.Now().Unix())

	fileExtension := JPGExtension
	switch {
	case strings.Contains(thumbnail, PNGPrefix):
		fileExtension = PNGExtension
	case strings.Contains(thumbnail, WEBPPrefix):
		fileExtension = WEBPExtension
	}

	thumbnailKey += fileExtension

	imageDto := model.ImageDto{
		Key:    thumbnailKey,
		Base64: thumbnail,
	}

	_, uploadResponses, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf(ThumbnailDirPattern, playlistID), []model.ImageDto{imageDto})
	if err != nil {
		return nil, fmt.Errorf("failed to upload thumbnail: %w", err)
	}

	//if len(uploadResponses) > 0 {
	//	update := bson.M{FieldThumbnail: uploadResponses[0].Url}
	//	if updateErr := ps.playlistRepo.UpdatePlaylist(ctx, playlistID, update); updateErr != nil {
	//		return nil, fmt.Errorf("failed to update playlist with thumbnail URL: %w", updateErr)
	//	}
	//}

	return &uploadResponses, nil
}

// UpdatePlaylist updates a playlist
func (ps *playlistImplService) UpdatePlaylist(ctx context.Context, playlistID string, userInfo *model.JwtPayloadKc, args model.UpdatePlaylistArgs) (*model.PlaylistWithVideos, error) {
	// Guard clause: validate input
	if userInfo == nil {
		return nil, fmt.Errorf("user info cannot be empty")
	}
	if playlistID == "" {
		return nil, fmt.Errorf("playlist ID cannot be empty")
	}

	userID := userInfo.Sub.String()
	before := make(map[string]interface{})
	after := make(map[string]interface{})

	playlist, err := ps.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return nil, fmt.Errorf("playlist not found")
		}
		ps.logger.Error("failed to get playlist by ID", "playlistID", playlistID, "error", err)
		return nil, fmt.Errorf("failed to get playlist: %w", err)
	}

	if playlist.CreatedBy != userID {
		return nil, fmt.Errorf("access denied: only playlist owner can update")
	}

	listReels := make([]model.ReelResponse, len(args.VideoIDs))
	logEntry := utils.CreateLogEntryFromReel(*userInfo, model.LogActionUpdatePlaylist, &model.ReelBaseInfo{Title: playlist.Name}, model.LogStatusSuccess, nil)
	if len(args.VideoIDs) > 0 {
		g, gCtx := errgroup.WithContext(ctx)
		mu := sync.Mutex{}

		for idx, videoID := range args.VideoIDs {
			videoID := videoID // Create local copy for goroutine
			idx := idx         // Create local copy for goroutine
			g.Go(func() error {
				defer func() {
					if r := recover(); r != nil {
						ps.logger.Error("panic in video validation during update", "videoID", videoID, "error", r)
					}
				}()
				reelResponse, err := ps.ValidateVideoForPlaylist(gCtx, videoID)
				logEntry = utils.CreateLogEntryFromReel(*userInfo, model.LogActionUpdatePlaylist, &reelResponse.ReelBaseInfo, model.LogStatusSuccess, nil)
				if err != nil {
					errStr := err.Error()
					logEntry = utils.CreateLogEntryFromReel(*userInfo, model.LogActionUpdatePlaylist, &reelResponse.ReelBaseInfo, model.LogStatusFailed, &errStr)
					if _, ok := before["items"]; !ok {
						before["items"] = []interface{}{logEntry.Before}
					} else {
						before["items"] = append(before["items"].([]interface{}), logEntry.Before)
					}
					logEntry.After.(map[string]interface{})["playlist_id"] = playlistID
					if _, ok := after["items"]; !ok {
						after["items"] = []interface{}{logEntry.After}
					} else {
						after["items"] = append(after["items"].([]interface{}), logEntry.After)
					}
					return fmt.Errorf("failed to validate video %s: %w", videoID, err)
				}
				if _, ok := before["items"]; !ok {
					before["items"] = []interface{}{logEntry.Before}
				} else {
					before["items"] = append(before["items"].([]interface{}), logEntry.Before)
				}
				logEntry.After.(map[string]interface{})["playlist_id"] = playlistID
				if _, ok := after["items"]; !ok {
					after["items"] = []interface{}{logEntry.After}
				} else {
					after["items"] = append(after["items"].([]interface{}), logEntry.After)
				}
				mu.Lock()
				listReels[idx] = *reelResponse
				mu.Unlock()
				return nil
			})
		}

		if err := g.Wait(); err != nil {
			ps.logger.Error("failed to validate videos for playlist update", "playlistID", playlistID, "error", err)
			if err := logs.LogService().CreateLog(ctx, model.Log{
				Before: before,
				After:  after,
				Action: model.LogActionUpdatePlaylist,
				Status: model.LogStatusFailed,
				Email:  userInfo.Email,
				Who:    userInfo.Sub.String(),
			}); err != nil {
				global.Logger.Error("Failed to create log entry for update playlist", zap.Error(err))
			}
			return nil, fmt.Errorf("video validation failed: %w", err)
		}

		_, err = ps.playlistRepo.UpdatePlaylistData(ctx, playlistID, listReels, userID)
		if err != nil {
			ps.logger.Error("failed to update playlist data", "playlistID", playlistID, "error", err)
			if err := logs.LogService().CreateLog(ctx, model.Log{
				Before: before,
				After:  after,
				Action: model.LogActionUpdatePlaylist,
				Status: model.LogStatusFailed,
				Email:  userInfo.Email,
				Who:    userInfo.Sub.String(),
			}); err != nil {
				global.Logger.Error("Failed to create log entry for update playlist", zap.Error(err))
			}
			return nil, fmt.Errorf("failed to update playlist data: %w", err)
		}
	} else {
		logEntry.Before.(map[string]interface{})["Title"] = playlist.Name
		logEntry.Before.(map[string]interface{})["Description"] = playlist.Description
		logEntry.Before.(map[string]interface{})["Thumbnail"] = playlist.Thumbnail
		logEntry.Before.(map[string]interface{})["VideoCount"] = playlist.VideoCount
		logEntry.Before.(map[string]interface{})["UpdatedBy"] = playlist.UpdatedBy
	}

	// Build update document
	update := bson.M{}
	if args.Name != nil {
		update[FieldName] = *args.Name
	}
	if args.Description != nil {
		update[FieldDescription] = *args.Description
	}
	if args.Thumbnail != nil {
		uploadResponses, err := ps.handleThumbnailUpload(ctx, playlistID, *args.Thumbnail)

		if err != nil || uploadResponses == nil || len(*uploadResponses) == 0 {
			ps.logger.Error("failed to handle thumbnail upload during update", "playlistID", playlistID, "error", err)
			return nil, fmt.Errorf("failed to handle thumbnail: %w", err)
		}

		update[FieldThumbnail] = (*uploadResponses)[0].Url
	}

	update[FieldVideoCount] = len(listReels)
	update[FieldUpdatedBy] = userID

	err = ps.playlistRepo.UpdatePlaylist(ctx, playlistID, update)
	if err != nil {
		ps.logger.Error("failed to update playlist", "playlistID", playlistID, "error", err)
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionUpdatePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for update playlist", zap.Error(err))
		}
		return nil, fmt.Errorf("failed to update playlist: %w", err)
	}

	if args.IsMergedPlatforms != nil && *args.IsMergedPlatforms {
		_, err = ps.MergePlaylists(ctx, userID, playlistID)
		if err != nil {
			ps.logger.Error("failed to merge platforms", "playlistID", playlistID, "error", err)
			return nil, fmt.Errorf("failed to merge platforms: %w", err)
		}
	}

	updatedPlaylist, err := ps.GetPlaylistVideosDetail(ctx, playlistID, userID)
	if err != nil {
		ps.logger.Error("failed to get updated playlist details", "playlistID", playlistID, "error", err)
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionUpdatePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for update playlist", zap.Error(err))
		}
		return nil, fmt.Errorf("failed to get updated playlist details: %w", err)
	}

	logEntry.After.(map[string]interface{})["Title"] = updatedPlaylist.Playlist.Name
	logEntry.After.(map[string]interface{})["Description"] = updatedPlaylist.Playlist.Description
	logEntry.After.(map[string]interface{})["Thumbnail"] = updatedPlaylist.Playlist.Thumbnail
	logEntry.After.(map[string]interface{})["VideoCount"] = updatedPlaylist.Playlist.VideoCount
	logEntry.After.(map[string]interface{})["UpdatedBy"] = updatedPlaylist.Playlist.UpdatedBy

	if _, ok := after["items"]; !ok {
		if _, ok := before["items"]; !ok {
			before["items"] = []interface{}{logEntry.Before}
		} else {
			before["items"] = append(before["items"].([]interface{}), logEntry.Before)
		}
		logEntry.After.(map[string]interface{})["playlist_id"] = playlistID
		if _, ok := after["items"]; !ok {
			after["items"] = []interface{}{logEntry.After}
		} else {
			after["items"] = append(after["items"].([]interface{}), logEntry.After)
		}
	}

	if err := logs.LogService().CreateLog(ctx, model.Log{
		Before: before,
		After:  after,
		Action: model.LogActionUpdatePlaylist,
		Status: model.LogStatusSuccess,
		Email:  userInfo.Email,
		Who:    userInfo.Sub.String(),
	}); err != nil {
		global.Logger.Error("Failed to create log entry for update playlist", zap.Error(err))
	}

	return updatedPlaylist, nil
}

// DeletePlaylist deletes a playlist
func (ps *playlistImplService) DeletePlaylist(ctx context.Context, playlistID string, userInfo *model.JwtPayloadKc) error {
	if userInfo == nil {
		return fmt.Errorf("user info cannot be empty")
	}
	if playlistID == "" {
		return fmt.Errorf("playlist ID cannot be empty")
	}

	userID := userInfo.Sub.String()
	before := make(map[string]interface{})
	after := make(map[string]interface{})

	playlist, err := ps.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		errStr := err.Error()
		logEntry := utils.CreateLogEntryFromReel(*userInfo, model.LogActionUpdatePlaylist, &model.ReelBaseInfo{Title: playlistID}, model.LogStatusFailed, &errStr)
		if _, ok := before["items"]; !ok {
			before["items"] = []interface{}{logEntry.Before}
		} else {
			before["items"] = append(before["items"].([]interface{}), logEntry.Before)
		}
		logEntry.After.(map[string]interface{})["playlist_id"] = playlistID
		if _, ok := after["items"]; !ok {
			after["items"] = []interface{}{logEntry.After}
		} else {
			after["items"] = append(after["items"].([]interface{}), logEntry.After)
		}

		if errors.Is(mongo.ErrNoDocuments, err) {
			if err := logs.LogService().CreateLog(ctx, model.Log{
				Before: before,
				After:  after,
				Action: model.LogActionDeletePlaylist,
				Status: model.LogStatusFailed,
				Email:  userInfo.Email,
				Who:    userInfo.Sub.String(),
			}); err != nil {
				global.Logger.Error("Failed to create log entry for delete playlist", zap.Error(err))
			}
			return fmt.Errorf("playlist not found")
		}
		ps.logger.Error("failed to get playlist by ID", "playlistID", playlistID, "error", err)
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionDeletePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for delete playlist", zap.Error(err))
		}
		return fmt.Errorf("failed to get playlist: %w", err)
	}

	//if playlist.CreatedBy != userID {
	//	if err := logs.LogService().CreateLog(ctx, model.Log{
	//		Before: before,
	//		After:  after,
	//		Action: model.LogActionDeletePlaylist,
	//		Status: model.LogStatusFailed,
	//		Email:  userInfo.Email,
	//		Who:    userInfo.Sub.String(),
	//	}); err != nil {
	//		global.Logger.Error("Failed to create log entry for delete playlist", zap.Error(err))
	//	}
	//	return fmt.Errorf("access denied: only playlist owner can delete")
	//}

	logEntry := utils.CreateLogEntryFromReel(*userInfo, model.LogActionUpdatePlaylist, &model.ReelBaseInfo{Title: playlist.Name}, model.LogStatusFailed, nil)
	if _, ok := before["items"]; !ok {
		before["items"] = []interface{}{logEntry.Before}
	} else {
		before["items"] = append(before["items"].([]interface{}), logEntry.Before)
	}
	logEntry.After.(map[string]interface{})["playlist_id"] = playlistID
	if _, ok := after["items"]; !ok {
		after["items"] = []interface{}{logEntry.After}
	} else {
		after["items"] = append(after["items"].([]interface{}), logEntry.After)
	}

	err = ps.playlistRepo.DeletePlaylist(ctx, playlistID)
	if err != nil {
		ps.logger.Error("failed to delete playlist", "playlistID", playlistID, "error", err)
		if err := logs.LogService().CreateLog(ctx, model.Log{
			Before: before,
			After:  after,
			Action: model.LogActionDeletePlaylist,
			Status: model.LogStatusFailed,
			Email:  userInfo.Email,
			Who:    userInfo.Sub.String(),
		}); err != nil {
			global.Logger.Error("Failed to create log entry for delete playlist", zap.Error(err))
		}
		return fmt.Errorf("failed to delete playlist: %w", err)
	}

	if err := logs.LogService().CreateLog(ctx, model.Log{
		Before: before,
		After:  after,
		Action: model.LogActionDeletePlaylist,
		Status: model.LogStatusSuccess,
		Email:  userInfo.Email,
		Who:    userInfo.Sub.String(),
	}); err != nil {
		global.Logger.Error("Failed to create log entry for delete playlist", zap.Error(err))
	}

	return nil
}

// GetPlaylistsWithPagination gets playlists with pagination
func (ps *playlistImplService) GetPlaylistsWithPagination(ctx context.Context, params model.PlaylistPaginationParams, userID *string, apiKey string) (*model.PlaylistPaginationResponse, error) {
	page := DefaultPage
	pageSize := DefaultPageSize
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	filter := ps.buildPlaylistFilter(params, userID)

	total, err := ps.playlistRepo.CountPlaylists(ctx, filter)
	if err != nil {
		ps.logger.Error("failed to count playlists", "error", err)
		return nil, fmt.Errorf("failed to count playlists: %w", err)
	}

	opts := options.Find().
		SetSkip(int64((page - 1) * pageSize)).
		SetLimit(int64(pageSize))

	if params.Sort != nil && *params.Sort != "" {
		opts.SetSort(bson.M{*params.Sort: SortOrderDESC})
	} else {
		opts.SetSort(bson.M{FieldCreatedAt: SortOrderDESC})
	}

	playlistsData, err := ps.playlistRepo.FindPlaylistsWithPagination(ctx, filter, opts)
	if err != nil {
		ps.logger.Error("failed to find playlists with pagination", "error", err)
		return nil, fmt.Errorf("failed to find playlists: %w", err)
	}

	// Build response with pre-allocation
	playlistResponses := make([]model.PlaylistResponse, 0, len(playlistsData))
	for _, playlist := range playlistsData {
		response, err := ps.playlistMapper.BuildPlaylistResponse(ctx, playlist, "", apiKey, ps.userService)
		if err != nil {
			ps.logger.Error("failed to build playlist response", "playlistID", playlist.ID.Hex(), "error", err)
			continue
		}
		playlistResponses = append(playlistResponses, *response)
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.PlaylistPaginationResponse{
		Playlists:  playlistResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetPlaylistsWithCursor gets playlists with cursor-based pagination
func (s *playlistImplService) GetPlaylistsWithCursor(ctx context.Context, params model.PlaylistCursorParams, userID *string, apiKey string) (*model.PlaylistCursorResponse, error) {
	limit := 20
	if params.Limit != nil {
		limit = *params.Limit
	}

	filter := s.buildPlaylistFilterForCursor(params, userID)

	if params.Cursor != nil && *params.Cursor != "" {
		cursorInfo, err := pagination.DecodeCursor(*params.Cursor)
		if err == nil && cursorInfo != nil {
			filter["updated_at"] = bson.M{"$lt": cursorInfo.CreatedAt}
		}
	}

	opts := options.Find().
		SetLimit(int64(limit + 1))

	sorted := -1

	if params.Sorted != nil {
		if *params.Sorted == string(model.ReelSortedASC) {
			sorted = 1
		}
	}

	if params.Sort != nil && *params.Sort != "" {
		opts.SetSort(bson.M{*params.Sort: sorted})
	} else {
		opts.SetSort(bson.M{"updated_at": sorted})
	}

	playlistsData, err := s.playlistRepo.FindPlaylistsWithCursor(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	// Check if there's next page
	hasNext := len(playlistsData) > limit
	if hasNext {
		playlistsData = playlistsData[:limit]
	}

	// Build response
	playlistResponses := []model.PlaylistResponse{}
	for _, playlist := range playlistsData {
		response, err := s.playlistMapper.BuildPlaylistResponse(ctx, playlist, "", apiKey, s.userService)
		if err != nil {
			continue
		}
		playlistResponses = append(playlistResponses, *response)
	}

	// Generate next cursor
	var nextCursor string
	if hasNext && len(playlistsData) > 0 {
		lastPlaylist := playlistsData[len(playlistsData)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastPlaylist.ID,
			CreatedAt: lastPlaylist.UpdatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	total, _ := s.playlistRepo.CountPlaylists(ctx, s.buildPlaylistFilterForCursor(params, userID))

	res := &model.PlaylistCursorResponse{
		Playlists: playlistResponses,
		Total:     total,
		HasNext:   hasNext,
		Limit:     limit,
	}
	if nextCursor != "" {
		res.NextCursor = &nextCursor
	}
	return res, nil
}

// GetMyPlaylists gets playlists created by the user
func (s *playlistImplService) GetMyPlaylists(ctx context.Context, userID string, params model.PlaylistCursorParams) (*model.PlaylistCursorResponse, error) {
	return s.GetPlaylistsWithCursor(ctx, params, &userID, "")
}

// AddVideoToPlaylist adds a video to a playlist
func (s *playlistImplService) AddVideoToPlaylist(ctx context.Context, playlistID string, userID string, args model.AddVideoToPlaylistArgs) (*model.PlaylistVideoResponse, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	if playlist.CreatedBy != userID {
		return nil, mongo.ErrNoDocuments
	}

	video, err := s.ValidateVideoForPlaylist(ctx, args.VideoID)
	if err != nil {
		return nil, err
	}

	_, err = s.playlistRepo.GetVideoInPlaylist(ctx, playlistID, args.VideoID)
	if err == nil {
		return nil, fmt.Errorf("video already exists in playlist")
	}

	// Add video to playlist
	playlistVideo := model.PlaylistVideo{
		PlaylistID:     playlist.ID,
		VideoID:        args.VideoID,
		VideoTitle:     video.Title,
		VideoThumbnail: video.Thumbnail.URL,
		VideoDuration:  video.Media[0].Duration,
		Position:       0, // Will be set in repository
		AddedBy:        userID,
	}

	if args.Position != nil {
		playlistVideo.Position = *args.Position
	}

	addedVideo, err := s.playlistRepo.AddVideoToPlaylist(ctx, playlistVideo)
	if err != nil {
		return nil, err
	}

	return s.playlistMapper.BuildPlaylistVideoResponse(ctx, addedVideo, "")
}

// RemoveVideoFromPlaylist removes a video from a playlist
func (s *playlistImplService) RemoveVideoFromPlaylist(ctx context.Context, playlistID string, userID string, args model.RemoveVideoFromPlaylistArgs) error {
	// Check if user owns the playlist
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return err
	}

	if playlist.CreatedBy != userID {
		return mongo.ErrNoDocuments
	}

	return s.playlistRepo.RemoveVideoFromPlaylist(ctx, playlistID, args.VideoID)
}

// UpdateVideoPosition updates a video's position in a playlist
func (s *playlistImplService) UpdateVideoPosition(ctx context.Context, playlistID string, userID string, args model.UpdateVideoPositionArgs) error {
	// Check if user owns the playlist
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return err
	}

	if playlist.CreatedBy != userID {
		return mongo.ErrNoDocuments
	}

	return s.playlistRepo.UpdateVideoPosition(ctx, playlistID, args.VideoID, args.Position)
}

// GetPlaylistVideos gets videos in a playlist
func (s *playlistImplService) GetPlaylistVideos(ctx context.Context, playlistID string, params model.PlaylistVideosPaginationParams, userID *string, apiKey string) (*model.PlaylistVideosPaginationResponse, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	// Check visibility permissions
	if !s.canAccessPlaylist(&playlist, userID) {
		return nil, mongo.ErrNoDocuments
	}

	page := 1
	pageSize := 20
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	// Count total videos
	total, err := s.playlistRepo.CountPlaylistVideos(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	// Build find options
	opts := options.Find().
		SetSkip(int64((page - 1) * pageSize)).
		SetLimit(int64(pageSize))

	sortOrder := 1 // Default ASC
	if params.Sort != nil && *params.Sort == -1 {
		sortOrder = -1
	}
	opts.SetSort(bson.M{"position": sortOrder})

	videos, err := s.playlistRepo.GetPlaylistVideos(ctx, playlistID, bson.M{}, opts)
	if err != nil {
		return nil, err
	}

	// Build response
	videoResponses := []model.PlaylistVideoResponse{}
	for _, video := range videos {
		response, err := s.playlistMapper.BuildPlaylistVideoResponse(ctx, video, apiKey)
		if err != nil {
			continue
		}
		videoResponses = append(videoResponses, *response)
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.PlaylistVideosPaginationResponse{
		Videos:     videoResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetPlaylistVideosDetail returns playlist info with full playlist videos
func (s *playlistImplService) GetPlaylistVideosDetail(ctx context.Context, playlistID string, userID string) (*model.PlaylistWithVideos, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	if playlist.Status == model.PlaylistStatusDeleted {
		return nil, mongo.ErrNoDocuments
	}

	var userIDPtr *string
	if userID != "" {
		userIDPtr = &userID
	}
	if !s.canAccessPlaylist(&playlist, userIDPtr) {
		return nil, mongo.ErrNoDocuments
	}

	opts := options.Find().SetSort(bson.M{"position": 1})
	videos, err := s.playlistRepo.GetPlaylistVideos(ctx, playlistID, bson.M{}, opts)
	if err != nil {
		return nil, err
	}

	videoResponses := make([]model.PlaylistVideoResponse, 0, len(videos))
	for _, video := range videos {
		response, err := s.playlistMapper.BuildPlaylistVideoResponse(ctx, video, "")
		if err != nil {
			continue
		}

		reelDetail, err := s.GetReelDetailForDashboard(ctx, video.VideoID)
		if err == nil {
			response.Video = reelDetail
		} else {
			global.Logger.Error("failed to get reel detail for dashboard", zap.Error(err))
		}

		videoResponses = append(videoResponses, *response)
	}

	var stats *model.PlaylistStats
	statsData, err := s.playlistRepo.GetPlaylistStats(ctx, playlistID)
	if err == nil {
		stats = &statsData
	}

	return &model.PlaylistWithVideos{
		Playlist: playlist,
		Videos:   videoResponses,
		Stats:    stats,
	}, nil
}

// GetPlaylistVideosWithCursor gets playlist videos with cursor-based pagination for users
func (s *playlistImplService) GetPlaylistVideosWithCursor(ctx context.Context, playlistID string, params model.PlaylistVideosCursorParams, userID string, apiKey string) (*model.PlaylistVideosCursorResponse, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	if playlist.Status != model.PlaylistStatusActive || playlist.Visibility != model.PlaylistVisibilityPublic {
		return nil, mongo.ErrNoDocuments
	}

	limit := 20
	if params.Limit != nil {
		limit = *params.Limit
	}

	filter := bson.M{"playlist_id": playlist.ID}

	if params.Cursor != nil && *params.Cursor != "" {
		cursorInfo, err := pagination.DecodeCursorForPlaylistVideos(*params.Cursor)
		if err == nil && cursorInfo != nil {
			filter["position"] = bson.M{"$gt": cursorInfo.Position}
		}
	}

	opts := options.Find().
		SetLimit(int64(limit + 1)).
		SetSort(bson.M{"position": 1})

	videos, err := s.playlistRepo.GetPlaylistVideos(ctx, playlistID, filter, opts)
	if err != nil {
		return nil, err
	}

	hasNext := len(videos) > limit
	if hasNext {
		videos = videos[:limit]
	}

	videoResponses := make([]model.PlaylistVideoResponse, 0, len(videos))
	for _, video := range videos {
		response, err := s.playlistMapper.BuildPlaylistVideoResponse(ctx, video, "")
		if err != nil {
			continue
		}

		reelDetail, err := s.GetReelDetailForDashboard(ctx, video.VideoID)
		if err == nil {
			response.Video = reelDetail
		} else {
			global.Logger.Error("failed to get reel detail for dashboard", zap.Error(err))
		}

		videoResponses = append(videoResponses, *response)
	}

	var nextCursor string
	if hasNext && len(videos) > 0 {
		lastVideo := videos[len(videos)-1]
		cursorInfo := pagination.CursorInfoForPlaylistVideos{
			ID:       lastVideo.ID,
			Position: lastVideo.Position,
		}
		fmt.Println(cursorInfo)
		nextCursor, _ = pagination.EncodeCursorForPlaylistVideos(cursorInfo)
	}

	total, _ := s.playlistRepo.CountPlaylistVideos(ctx, playlistID)

	res := &model.PlaylistVideosCursorResponse{
		Playlist: playlist,
		Videos:   videoResponses,
		Total:    total,
		HasNext:  hasNext,
		Limit:    limit,
	}
	if nextCursor != "" {
		res.NextCursor = &nextCursor
	}

	return res, nil
}

func (s *playlistImplService) BatchAddVideosToNewPlaylist(ctx context.Context, playlistID string, userID string, listReels []model.ReelResponse) ([]model.PlaylistVideoResponse, error) {
	var (
		playlistInfo model.Playlist
		err          error
	)
	//global.Logger.Info("BatchAddVideosToNewPlaylist request", zap.Any("playlistID", playlistID), zap.Any("userID", userID), zap.Any("listReels", listReels))

	playlistInfo, err = s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		global.Logger.Error("failed to get playlist by id", zap.Error(err))
		return []model.PlaylistVideoResponse{}, fmt.Errorf("failed to get playlist by id: %w", err)
	}

	if playlistInfo.CreatedBy != userID {
		return nil, mongo.ErrNoDocuments
	}
	addedVideos, err := s.playlistRepo.BatchAddVideosToPlaylist(ctx, playlistID, listReels, userID)
	if err != nil {
		return nil, err
	}

	// Build response
	var responses []model.PlaylistVideoResponse
	for _, video := range addedVideos {
		response, err := s.playlistMapper.BuildPlaylistVideoResponse(ctx, video, "")
		if err != nil {
			continue
		}
		responses = append(responses, *response)
	}

	return responses, nil
}

// BatchAddVideosToPlaylist adds multiple videos to a playlist
func (s *playlistImplService) BatchAddVideosToPlaylist(ctx context.Context, playlistID string, userID string, args model.BatchAddVideosToPlaylistArgs) ([]model.PlaylistVideoResponse, error) {
	var (
		mu           sync.Mutex
		playlistInfo model.Playlist
	)

	listReels := make([]model.ReelResponse, len(args.VideoIDs))

	g, gCtx := errgroup.WithContext(ctx)
	for i, videoID := range args.VideoIDs {
		vidID := videoID
		idx := i
		g.Go(func() error {
			defer func() {
				if r := recover(); r != nil {
					s.logger.Error("panic in video validation", "videoID", vidID, "error", r)
				}
			}()
			reelResponse, err := s.ValidateVideoForPlaylist(gCtx, vidID)
			if err != nil {
				return fmt.Errorf("failed to validate video %s: %w", videoID, err)
			}
			mu.Lock()
			listReels[idx] = *reelResponse
			mu.Unlock()
			return nil
		})
	}
	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in getting playlist videos detail", "error", r)
			}
		}()
		var err error
		info, err := s.playlistRepo.GetPlaylistByID(gCtx, playlistID)
		if err != nil {
			return fmt.Errorf("failed to get playlist by id %w", err)
		}
		playlistInfo = info
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to fetch playlist data: %w", err)
	}

	// Check ownership
	if playlistInfo.CreatedBy != userID {
		return nil, mongo.ErrNoDocuments
	}

	if len(listReels) == 0 {
		return []model.PlaylistVideoResponse{}, nil
	}

	addedVideos, err := s.playlistRepo.BatchAddVideosToPlaylist(ctx, playlistID, listReels, userID)
	if err != nil {
		return nil, err
	}

	// Build response - initialize with empty slice
	responses := make([]model.PlaylistVideoResponse, 0, len(addedVideos))
	for _, video := range addedVideos {
		response, err := s.playlistMapper.BuildPlaylistVideoResponse(ctx, video, "")
		if err != nil {
			continue
		}
		responses = append(responses, *response)
	}

	return responses, nil
}

// BatchRemoveVideosFromPlaylist removes multiple videos from a playlist
func (s *playlistImplService) BatchRemoveVideosFromPlaylist(ctx context.Context, playlistID string, userID string, args model.BatchRemoveVideosFromPlaylistArgs) error {
	// Check if user owns the playlist
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return err
	}

	if playlist.CreatedBy != userID {
		return mongo.ErrNoDocuments
	}

	return s.playlistRepo.BatchRemoveVideosFromPlaylist(ctx, playlistID, args.VideoIDs)
}

// ReorderPlaylistVideos reorders videos in a playlist
func (s *playlistImplService) ReorderPlaylistVideos(ctx context.Context, playlistID string, userID string, args model.ReorderPlaylistVideosArgs) error {
	// Check if user owns the playlist
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return err
	}

	if playlist.CreatedBy != userID {
		return mongo.ErrNoDocuments
	}

	return s.playlistRepo.ReorderPlaylistVideos(ctx, playlistID, args.VideoPositions)
}

// GetPlaylistStats gets playlist statistics
func (s *playlistImplService) GetPlaylistStats(ctx context.Context, playlistID string) (*model.PlaylistStats, error) {
	res, err := s.playlistRepo.GetPlaylistStats(ctx, playlistID)
	return &res, err
}

// GetDashboardStats gets dashboard statistics
func (s *playlistImplService) GetDashboardStats(ctx context.Context) (*model.DashboardPlaylistStats, error) {
	res, err := s.playlistRepo.GetDashboardPlaylistStats(ctx)
	return &res, err
}

// IncrementPlaylistViews increments playlist view count
func (s *playlistImplService) IncrementPlaylistViews(ctx context.Context, playlistID string) error {
	_, err := s.playlistRepo.IncPlaylistStats(ctx, playlistID, bson.M{"total_views": 1})
	return err
}

// IncrementPlaylistLikes increments playlist like count
func (s *playlistImplService) IncrementPlaylistLikes(ctx context.Context, playlistID string) error {
	_, err := s.playlistRepo.IncPlaylistStats(ctx, playlistID, bson.M{"total_likes": 1})
	return err
}

// GetPlaylistsByVideoID gets all playlists that contain a specific video
func (ps *playlistImplService) GetPlaylistsByVideoID(ctx context.Context, videoID string, userID *string, apiKey string) ([]model.PlaylistResponse, error) {
	// Guard clause: validate input
	if videoID == "" {
		return nil, fmt.Errorf("video ID cannot be empty")
	}

	playlistsData, err := ps.playlistRepo.GetPlaylistsByVideoID(ctx, videoID)
	if err != nil {
		ps.logger.Error("failed to get playlists by video ID", "videoID", videoID, "error", err)
		return nil, fmt.Errorf("failed to get playlists by video ID: %w", err)
	}

	responses := make([]model.PlaylistResponse, 0, len(playlistsData))
	for _, playlist := range playlistsData {
		if !ps.canAccessPlaylist(&playlist, userID) {
			continue
		}

		userIDStr := ""
		if userID != nil {
			userIDStr = *userID
		}

		response, err := ps.playlistMapper.BuildPlaylistResponse(ctx, playlist, userIDStr, apiKey, ps.userService)
		if err != nil {
			ps.logger.Error("failed to build playlist response", "playlistID", playlist.ID.Hex(), "error", err)
			continue
		}
		responses = append(responses, *response)
	}

	return responses, nil
}

// ValidateVideoForPlaylist validates if a video can be added to a playlist
func (ps *playlistImplService) ValidateVideoForPlaylist(ctx context.Context, videoID string) (*model.ReelResponse, error) {
	// Guard clause: validate input
	if videoID == "" {
		return nil, fmt.Errorf("video ID cannot be empty")
	}

	strStatus := string(model.Published)
	isExists, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, videoID, nil, "", &strStatus)
	if err != nil {
		ps.logger.Error("failed to get reel for validation", "videoID", videoID, "error", err)
		return nil, fmt.Errorf("failed to get reel: %w", err)
	}
	if isExists.ApprovingStatus != model.ReelApprovingStatusApproved && isExists.ApprovingStatus != model.ReelApprovingStatusPublished || isExists.Status != model.Published {
		return nil, fmt.Errorf("reel is not available to add into a playlist")
	}

	return isExists, nil
}

// GetPlaylistVideoByID gets a playlist video by its ID
func (ps *playlistImplService) GetPlaylistVideoByID(ctx context.Context, playlistVideoID string) (*model.PlaylistVideo, error) {
	// Guard clause: validate input
	if playlistVideoID == "" {
		return nil, fmt.Errorf("playlist video ID cannot be empty")
	}

	video, err := ps.playlistRepo.GetPlaylistVideoByID(ctx, playlistVideoID)
	if err != nil {
		ps.logger.Error("failed to get playlist video by ID", "playlistVideoID", playlistVideoID, "error", err)
		return nil, fmt.Errorf("failed to get playlist video: %w", err)
	}

	return video, nil
}

// GetReelDetailForDashboard gets reel detail for dashboard (no API key required)
func (ps *playlistImplService) GetReelDetailForDashboard(ctx context.Context, videoID string) (*model.ReelResponse, error) {
	// Guard clause: validate input
	if videoID == "" {
		return nil, fmt.Errorf("video ID cannot be empty")
	}

	strStatus := string(model.Published)
	reelDetail, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, videoID, nil, "", &strStatus)
	if err != nil {
		ps.logger.Error("failed to get reel detail for dashboard", "videoID", videoID, "error", err)
		return nil, fmt.Errorf("failed to get reel detail: %w", err)
	}

	if reelDetail.ApprovingStatus != model.ReelApprovingStatusApproved && reelDetail.ApprovingStatus != model.ReelApprovingStatusPublished || reelDetail.Status != model.Published {
		return nil, fmt.Errorf("reel is not available")
	}

	return reelDetail, nil
}

// Helper methods
func (s *playlistImplService) buildPlaylistFilter(params model.PlaylistPaginationParams, userID *string) bson.M {
	filter := bson.M{}

	if params.Status != nil {
		filter["status"] = *params.Status
	} else {
		filter["status"] = bson.M{"$ne": model.PlaylistStatusDeleted}
	}

	if params.Visibility != nil {
		filter["visibility"] = *params.Visibility
	} else if userID == nil {
		filter["visibility"] = model.PlaylistVisibilityPublic
	}

	if params.CreatedBy != nil {
		filter["created_by"] = *params.CreatedBy
	}

	if params.Search != nil && *params.Search != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": *params.Search, "$options": "i"}},
			{"description": bson.M{"$regex": *params.Search, "$options": "i"}},
		}
	}

	if len(params.Tags) > 0 {
		filter["tags"] = bson.M{"$in": params.Tags}
	}

	return filter
}

func (s *playlistImplService) buildPlaylistFilterForCursor(params model.PlaylistCursorParams, userID *string) bson.M {
	filter := bson.M{}

	if params.Status != nil {
		filter["status"] = *params.Status
	} else {
		filter["status"] = bson.M{"$ne": model.PlaylistStatusDeleted}
	}

	if params.Visibility != nil {
		filter["visibility"] = *params.Visibility
	} else if userID == nil {
		filter["visibility"] = model.PlaylistVisibilityPublic
	}

	//if userID != nil {
	//	filter["created_by"] = *userID
	//}

	if params.Search != nil && *params.Search != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": *params.Search, "$options": "i"}},
			{"description": bson.M{"$regex": *params.Search, "$options": "i"}},
		}
	}

	if len(params.Tags) > 0 {
		filter["tags"] = bson.M{"$in": params.Tags}
	}

	return filter
}

func (s *playlistImplService) canAccessPlaylist(playlist *model.Playlist, userID *string) bool {
	if userID != nil && playlist.CreatedBy == *userID {
		return true
	}

	if playlist.Visibility == model.PlaylistVisibilityPublic {
		return true
	}

	if playlist.Visibility == model.PlaylistVisibilityPrivate {
		return userID != nil && playlist.CreatedBy == *userID
	}

	return playlist.Visibility == model.PlaylistVisibilityUnlisted
}
