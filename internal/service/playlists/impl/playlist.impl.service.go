package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/mapper"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/playlists"
	"ecom/internal/service/r2"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/pkg/pagination"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

type playlistImplService struct {
	playlistRepo   repo.IPlaylistRepository
	userService    user.IUserService
	playlistMapper mapper.IPlaylistMapper
}

func NewPlaylistImplService(playlistRepo repo.IPlaylistRepository, userService user.IUserService, playlistMapper mapper.IPlaylistMapper) playlists.IPlaylistService {
	return &playlistImplService{
		playlistRepo:   playlistRepo,
		userService:    userService,
		playlistMapper: playlistMapper,
	}
}

func (s *playlistImplService) MergePlaylists(ctx context.Context, userID string, playlistID string) (*model.PlaylistWithVideos, error) {
	var (
		wg           sync.WaitGroup
		appsInfo     []types.ApplicationDto
		playlistData *model.PlaylistWithVideos
		err          error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		_, appsInfo, err = application.ApplicationInfo().GetApplicationInfo(ctx, &types.GetAcademicYearWithPaginationParams{})
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		playlistData, err = playlists.PlaylistService().GetPlaylistVideosDetail(ctx, playlistID, userID)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	var (
		platforms      []string
		mergePlatforms []string
		reelIds        []string
	)

	for _, videoData := range playlistData.Videos {
		reelIds = append(reelIds, videoData.VideoID)
		if videoData.Video.Platforms != nil && len(videoData.Video.Platforms) > 0 {
			platforms = append(platforms, videoData.Video.Platforms...)
		}
	}

	if len(platforms) > 0 {
		mergePlatforms = reels.ReelHandlerService().GetApiKeyFromReelTags(appsInfo, platforms)
	}

	mappedAppsInfo := make(map[string]string)

	for _, appInfo := range appsInfo {
		if _, ok := mappedAppsInfo[appInfo.Slug]; !ok {
			mappedAppsInfo[appInfo.Slug] = appInfo.Slug
		}
	}

	if len(mergePlatforms) > 0 {
		err = reels.ReelDashboardHandlerService().MergeReelPlatformsByIDs(ctx, reelIds, mergePlatforms)
		if err != nil {
			return nil, err
		}

		for idx, _ := range playlistData.Videos {
			playlistData.Videos[idx].Video.Platforms = mergePlatforms
		}
	}

	return playlistData, nil
}

// CreatePlaylist creates a new playlist
func (s *playlistImplService) CreatePlaylist(ctx context.Context, userID string, args model.CreatePlaylistArgs) (*model.PlaylistResponse, error) {
	playlist := model.Playlist{
		Name:        args.Name,
		Description: args.Description,
		CreatedBy:   userID,
		Status:      model.PlaylistStatusActive,
		Visibility:  model.PlaylistVisibilityPublic,
	}

	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		listReels   []model.ReelResponse
		validateErr error
	)

	for _, videoID := range args.VideoIDs {
		wg.Add(1)
		go func(vid string) {
			defer wg.Done()
			reelResponse, err := s.ValidateVideoForPlaylist(ctx, vid)
			if err != nil {
				mu.Lock()
				validateErr = err
				mu.Unlock()
				return
			}
			mu.Lock()
			listReels = append(listReels, *reelResponse)
			mu.Unlock()
		}(videoID)
	}
	wg.Wait()

	if validateErr != nil {
		global.Logger.Error("failed to validate video for playlist", zap.Error(validateErr))
		return nil, validateErr
	}

	playlist.VideoCount = len(listReels)
	createdPlaylist, err := s.playlistRepo.CreatePlaylist(ctx, playlist)
	if err != nil {
		global.Logger.Error("failed to create playlist", zap.Error(err))
		return nil, err
	}

	// Upload thumbnail to R2 if provided as base64
	if args.Thumbnail != "" && strings.HasPrefix(args.Thumbnail, "data:image/") {
		thumbnailKey := fmt.Sprintf("playlist-thumbnail-%s-%d", createdPlaylist.ID.Hex(), time.Now().Unix())

		fileExtension := ".jpg"
		if strings.Contains(args.Thumbnail, "image/png") {
			fileExtension = ".png"
		} else if strings.Contains(args.Thumbnail, "image/webp") {
			fileExtension = ".webp"
		}

		thumbnailKey += fileExtension

		imageDto := model.ImageDto{
			Key:    thumbnailKey,
			Base64: args.Thumbnail,
		}

		_, uploadResponses, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf("playlist-thumbnails-%s", createdPlaylist.ID.Hex()), []model.ImageDto{imageDto})
		if err != nil {
		} else if len(uploadResponses) > 0 {
			_ = s.playlistRepo.UpdatePlaylist(ctx, createdPlaylist.ID.Hex(), bson.M{"thumbnail": uploadResponses[0].Url})
			createdPlaylist.Thumbnail = uploadResponses[0].Url
		}
	} else if args.Thumbnail != "" {
		_ = s.playlistRepo.UpdatePlaylist(ctx, createdPlaylist.ID.Hex(), bson.M{"thumbnail": args.Thumbnail})
		createdPlaylist.Thumbnail = args.Thumbnail
	}

	_, err = s.BatchAddVideosToNewPlaylist(ctx, createdPlaylist.ID.Hex(), userID, listReels)
	if err != nil {
		global.Logger.Error("failed to batch add videos to new playlist", zap.Error(err))
		s.DeletePlaylist(ctx, createdPlaylist.ID.Hex(), userID)
		return nil, err
	}

	return s.playlistMapper.BuildPlaylistResponse(ctx, createdPlaylist, userID, "", s.userService)
}

// GetPlaylistByID retrieves a playlist by ID
func (s *playlistImplService) GetPlaylistByID(ctx context.Context, playlistID string, userID *string, apiKey string) (*model.PlaylistResponse, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	if !s.canAccessPlaylist(&playlist, userID) {
		return nil, mongo.ErrNoDocuments
	}

	return s.playlistMapper.BuildPlaylistResponse(ctx, playlist, *userID, apiKey, s.userService)
}

// UpdatePlaylist updates a playlist
func (s *playlistImplService) UpdatePlaylist(ctx context.Context, playlistID string, userID string, args model.UpdatePlaylistArgs) (*model.PlaylistWithVideos, error) {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	if playlist.CreatedBy != userID {
		return nil, mongo.ErrNoDocuments
	}

	listReels := make([]model.ReelResponse, len(args.VideoIDs))
	if len(args.VideoIDs) > 0 {
		var (
			wg          sync.WaitGroup
			mu          sync.Mutex
			validateErr error
		)

		for idx, videoID := range args.VideoIDs {
			wg.Add(1)
			go func(vid string, idx int) {
				defer wg.Done()
				reelResponse, err := s.ValidateVideoForPlaylist(ctx, vid)
				if err != nil {
					mu.Lock()
					validateErr = err
					mu.Unlock()
					return
				}
				mu.Lock()
				listReels[idx] = *reelResponse
				mu.Unlock()
			}(videoID, idx)
		}
		wg.Wait()

		if validateErr != nil {
			return nil, validateErr
		}

		_, err = s.playlistRepo.UpdatePlaylistData(ctx, playlistID, listReels, userID)
		if err != nil {
			return nil, err
		}
	}

	update := bson.M{}
	if args.Name != nil {
		update["name"] = *args.Name
	}
	if args.Description != nil {
		update["description"] = *args.Description
	}
	if args.Thumbnail != nil {
		if strings.HasPrefix(*args.Thumbnail, "data:image/") {
			thumbnailKey := fmt.Sprintf("playlist-thumbnail-%s-%d", playlistID, time.Now().Unix())

			base64Data := *args.Thumbnail

			fileExtension := ".jpg"
			if strings.Contains(*args.Thumbnail, "image/png") {
				fileExtension = ".png"
			} else if strings.Contains(*args.Thumbnail, "image/webp") {
				fileExtension = ".webp"
			}

			thumbnailKey += fileExtension

			imageDto := model.ImageDto{
				Key:    thumbnailKey,
				Base64: base64Data,
			}

			_, uploadResponses, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf("playlist-thumbnails-%s", playlistID), []model.ImageDto{imageDto})
			if err != nil {
				return nil, fmt.Errorf("failed to upload thumbnail to R2: %w", err)
			}

			if len(uploadResponses) > 0 {
				update["thumbnail"] = uploadResponses[0].Url
			}
		} else {
			return nil, fmt.Errorf("thumbnail is invalid base64")
		}
	}

	update["video_count"] = len(listReels)
	update["updated_by"] = userID

	err = s.playlistRepo.UpdatePlaylist(ctx, playlistID, update)
	if err != nil {
		return nil, err
	}

	if args.IsMergedPlatforms != nil && *args.IsMergedPlatforms {
		_, err = s.MergePlaylists(ctx, userID, playlistID)
		if err != nil {
			return nil, err
		}
	}

	updatedPlaylist, err := s.GetPlaylistVideosDetail(ctx, playlistID, userID)
	if err != nil {
		return nil, err
	}

	return updatedPlaylist, nil
}

// DeletePlaylist deletes a playlist
func (s *playlistImplService) DeletePlaylist(ctx context.Context, playlistID string, userID string) error {
	playlist, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
	if err != nil {
		return err
	}

	if playlist.CreatedBy != userID {
		return mongo.ErrNoDocuments
	}

	return s.playlistRepo.DeletePlaylist(ctx, playlistID)
}

// GetPlaylistsWithPagination gets playlists with pagination
func (s *playlistImplService) GetPlaylistsWithPagination(ctx context.Context, params model.PlaylistPaginationParams, userID *string, apiKey string) (*model.PlaylistPaginationResponse, error) {
	page := 1
	pageSize := 10
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	filter := s.buildPlaylistFilter(params, userID)

	total, err := s.playlistRepo.CountPlaylists(ctx, filter)
	if err != nil {
		return nil, err
	}

	opts := options.Find().
		SetSkip(int64((page - 1) * pageSize)).
		SetLimit(int64(pageSize))

	if params.Sort != nil && *params.Sort != "" {
		sortOrder := -1 // Default DESC
		opts.SetSort(bson.M{*params.Sort: sortOrder})
	} else {
		opts.SetSort(bson.M{"created_at": -1})
	}

	playlists, err := s.playlistRepo.FindPlaylistsWithPagination(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	// Build response
	var playlistResponses []model.PlaylistResponse
	for _, playlist := range playlists {
		response, err := s.playlistMapper.BuildPlaylistResponse(ctx, playlist, "", apiKey, s.userService)
		if err != nil {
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
		response, err := s.playlistMapper.BuildPlaylistResponse(ctx, playlist, *userID, apiKey, s.userService)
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

	return &model.PlaylistCursorResponse{
		Playlists:  playlistResponses,
		Total:      total,
		HasNext:    hasNext,
		NextCursor: nextCursor,
		Limit:      limit,
	}, nil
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

	videos, err := s.playlistRepo.GetPlaylistVideos(ctx, playlistID, opts)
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
	fmt.Println(playlistID, userID)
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
	videos, err := s.playlistRepo.GetPlaylistVideos(ctx, playlistID, opts)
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

func (s *playlistImplService) BatchAddVideosToNewPlaylist(ctx context.Context, playlistID string, userID string, listReels []model.ReelResponse) ([]model.PlaylistVideoResponse, error) {
	var (
		wg           sync.WaitGroup
		playlistInfo model.Playlist
		err          error
	)
	global.Logger.Info("BatchAddVideosToNewPlaylist request", zap.Any("playlistID", playlistID), zap.Any("userID", userID), zap.Any("listReels", listReels))
	wg.Add(1)
	go func() {
		defer wg.Done()
		playlistInfo, err = s.playlistRepo.GetPlaylistByID(ctx, playlistID)
		if err != nil {
			global.Logger.Error("failed to get playlist by id", zap.Error(err))
			return
		}
	}()
	wg.Wait()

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
		wg           sync.WaitGroup
		mu           sync.Mutex
		listReels    []model.ReelResponse
		playlistInfo model.Playlist
		playlistErr  error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		info, err := s.playlistRepo.GetPlaylistByID(ctx, playlistID)
		if err != nil {
			global.Logger.Error("failed to get playlist by id", zap.Error(err))
			playlistErr = err
			return
		}
		playlistInfo = info
	}()
	go func() {
		defer wg.Done()
		for _, videoID := range args.VideoIDs {
			reelResponse, err := s.ValidateVideoForPlaylist(ctx, videoID)
			if err == nil {
				mu.Lock()
				listReels = append(listReels, *reelResponse)
				mu.Unlock()
			} else {
				global.Logger.Error("failed to validate video for playlist", zap.Error(err))
			}
		}
	}()
	wg.Wait()

	// Check for playlist fetch error
	if playlistErr != nil {
		global.Logger.Error("failed to get playlist by id", zap.Error(playlistErr))
		return nil, playlistErr
	}

	// Check ownership
	if playlistInfo.CreatedBy != userID {
		return nil, mongo.ErrNoDocuments
	}

	// If no valid videos found, return empty slice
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
func (s *playlistImplService) GetPlaylistsByVideoID(ctx context.Context, videoID string, userID *string, apiKey string) ([]model.PlaylistResponse, error) {
	playlistsData, err := s.playlistRepo.GetPlaylistsByVideoID(ctx, videoID)
	if err != nil {
		return nil, err
	}

	var responses []model.PlaylistResponse
	for _, playlist := range playlistsData {
		if !s.canAccessPlaylist(&playlist, userID) {
			continue
		}

		response, err := s.playlistMapper.BuildPlaylistResponse(ctx, playlist, *userID, apiKey, s.userService)
		if err != nil {
			continue
		}
		responses = append(responses, *response)
	}

	return responses, nil
}

// ValidateVideoForPlaylist validates if a video can be added to a playlist
func (s *playlistImplService) ValidateVideoForPlaylist(ctx context.Context, videoID string) (*model.ReelResponse, error) {
	strStatus := string(model.Published)
	isExists, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, videoID, nil, "", &strStatus)
	if err != nil {
		return nil, err
	}
	if isExists.ApprovingStatus != model.ReelApprovingStatusApproved || isExists.Status != model.Published {
		return nil, fmt.Errorf("reel is not available to add into a playlist")
	}

	return isExists, nil
}

// GetPlaylistVideoByID gets a playlist video by its ID
func (s *playlistImplService) GetPlaylistVideoByID(ctx context.Context, playlistVideoID string) (*model.PlaylistVideo, error) {
	return s.playlistRepo.GetPlaylistVideoByID(ctx, playlistVideoID)
}

// GetReelDetailForDashboard gets reel detail for dashboard (no API key required)
func (s *playlistImplService) GetReelDetailForDashboard(ctx context.Context, videoID string) (*model.ReelResponse, error) {
	strStatus := string(model.Published)
	reelDetail, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, videoID, nil, "", &strStatus)
	if err != nil {
		return nil, err
	}

	if reelDetail.ApprovingStatus != model.ReelApprovingStatusApproved || reelDetail.Status != model.Published {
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

	if userID != nil {
		filter["created_by"] = *userID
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
