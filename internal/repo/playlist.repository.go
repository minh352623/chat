package repo

import (
	"context"
	"ecom/internal/model"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	playlistCollection      = "playlists"
	playlistVideoCollection = "playlist_videos"
	playlistStatsCollection = "playlist_stats"
)

type IPlaylistRepository interface {
	// Playlist CRUD operations
	CreatePlaylist(ctx context.Context, playlist model.Playlist) (model.Playlist, error)
	GetPlaylistByID(ctx context.Context, playlistID string) (model.Playlist, error)
	UpdatePlaylist(ctx context.Context, playlistID string, update bson.M) error
	DeletePlaylist(ctx context.Context, playlistID string) error
	CountPlaylists(ctx context.Context, filter bson.M) (int64, error)

	// Playlist queries with pagination
	FindPlaylistsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Playlist, error)
	FindPlaylistsWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Playlist, error)

	// Playlist video management
	AddVideoToPlaylist(ctx context.Context, playlistVideo model.PlaylistVideo) (model.PlaylistVideo, error)
	RemoveVideoFromPlaylist(ctx context.Context, playlistID, videoID string) error
	UpdateVideoPosition(ctx context.Context, playlistID, videoID string, position int) error
	GetPlaylistVideos(ctx context.Context, playlistID string, opts *options.FindOptionsBuilder) ([]model.PlaylistVideo, error)
	CountPlaylistVideos(ctx context.Context, playlistID string) (int64, error)
	GetVideoInPlaylist(ctx context.Context, playlistID, videoID string) (model.PlaylistVideo, error)
	GetPlaylistVideoByID(ctx context.Context, playlistVideoID string) (*model.PlaylistVideo, error)
	BatchAddVideosToPlaylist(ctx context.Context, playlistID string, listReels []model.ReelResponse, addedBy string) ([]model.PlaylistVideo, error)
	UpdatePlaylistData(ctx context.Context, playlistID string, listReels []model.ReelResponse, addedBy string) ([]model.PlaylistVideo, error)
	BatchRemoveVideosFromPlaylist(ctx context.Context, playlistID string, videoIDs []string) error
	ReorderPlaylistVideos(ctx context.Context, playlistID string, videoPositions []model.UpdateVideoPositionArgs) error

	// Playlist stats
	GetPlaylistStats(ctx context.Context, playlistID string) (model.PlaylistStats, error)
	UpdatePlaylistStats(ctx context.Context, playlistID string, update bson.M) error
	IncPlaylistStats(ctx context.Context, playlistID string, inc bson.M) (model.PlaylistStats, error)

	// Dashboard stats
	GetDashboardPlaylistStats(ctx context.Context) (model.DashboardPlaylistStats, error)

	// Helper methods
	UpdatePlaylistVideoCount(ctx context.Context, playlistID string, count int) error
	GetPlaylistsByVideoID(ctx context.Context, videoID string) ([]model.Playlist, error)
}

type playlistRepository struct {
	db *mongo.Database
}

func NewPlaylistRepository(db *mongo.Database) IPlaylistRepository {
	return &playlistRepository{db: db}
}

// CreatePlaylist creates a new playlist
func (r *playlistRepository) CreatePlaylist(ctx context.Context, playlist model.Playlist) (model.Playlist, error) {
	playlist.ID = bson.NewObjectID()
	playlist.CreatedAt = time.Now()
	playlist.UpdatedAt = time.Now()

	_, err := r.db.Collection(playlistCollection).InsertOne(ctx, playlist)
	if err != nil {
		return model.Playlist{}, err
	}

	return playlist, nil
}

// GetPlaylistByID retrieves a playlist by ID
func (r *playlistRepository) GetPlaylistByID(ctx context.Context, playlistID string) (model.Playlist, error) {
	objectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return model.Playlist{}, err
	}

	type playlistResult struct {
		playlist model.Playlist
		err      error
	}

	type statsResult struct {
		stats model.PlaylistStats
	}

	playlistCh := make(chan playlistResult, 1)
	statsCh := make(chan statsResult, 1)

	// Fetch playlist
	go func() {
		var playlist model.Playlist
		err := r.db.Collection(playlistCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&playlist)
		playlistCh <- playlistResult{playlist: playlist, err: err}
	}()

	// Fetch stats (may not exist for new playlists)
	go func() {
		var stats model.PlaylistStats
		_ = r.db.Collection(playlistStatsCollection).FindOne(ctx, bson.M{"playlist_id": objectID}).Decode(&stats)
		statsCh <- statsResult{stats: stats}
	}()

	// Wait for results
	playlistRes := <-playlistCh
	statsRes := <-statsCh

	if playlistRes.err != nil {
		return model.Playlist{}, playlistRes.err
	}

	// Apply stats if found (otherwise keep default values)
	playlist := playlistRes.playlist
	playlist.VideoCount = int(statsRes.stats.VideoCount)
	playlist.TotalViews = statsRes.stats.TotalViews
	playlist.TotalLikes = statsRes.stats.TotalLikes

	return playlist, nil
}

// UpdatePlaylist updates a playlist
func (r *playlistRepository) UpdatePlaylist(ctx context.Context, playlistID string, update bson.M) error {
	objectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	update["updated_at"] = time.Now()

	result, err := r.db.Collection(playlistCollection).UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// DeletePlaylist soft deletes a playlist
func (r *playlistRepository) DeletePlaylist(ctx context.Context, playlistID string) error {
	return r.UpdatePlaylist(ctx, playlistID, bson.M{"status": model.PlaylistStatusDeleted})
}

// CountPlaylists counts playlists with given filter
func (r *playlistRepository) CountPlaylists(ctx context.Context, filter bson.M) (int64, error) {
	return r.db.Collection(playlistCollection).CountDocuments(ctx, filter)
}

// FindPlaylistsWithPagination finds playlists with pagination
func (r *playlistRepository) FindPlaylistsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Playlist, error) {
	cursor, err := r.db.Collection(playlistCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var playlists []model.Playlist
	if err = cursor.All(ctx, &playlists); err != nil {
		return nil, err
	}

	return playlists, nil
}

// FindPlaylistsWithCursor finds playlists with cursor-based pagination
func (r *playlistRepository) FindPlaylistsWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Playlist, error) {
	cursor, err := r.db.Collection(playlistCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var playlists []model.Playlist
	if err = cursor.All(ctx, &playlists); err != nil {
		return nil, err
	}

	return playlists, nil
}

// AddVideoToPlaylist adds a video to a playlist
func (r *playlistRepository) AddVideoToPlaylist(ctx context.Context, playlistVideo model.PlaylistVideo) (model.PlaylistVideo, error) {
	playlistVideo.ID = bson.NewObjectID()
	playlistVideo.AddedAt = time.Now()

	// Get current max position
	var maxPosition struct {
		MaxPosition int `bson:"max_position"`
	}

	pipeline := []bson.M{
		{"$match": bson.M{"playlist_id": playlistVideo.PlaylistID}},
		{"$group": bson.M{"_id": nil, "max_position": bson.M{"$max": "$position"}}},
	}

	cursor, err := r.db.Collection(playlistVideoCollection).Aggregate(ctx, pipeline)
	if err == nil {
		defer cursor.Close(ctx)
		if cursor.Next(ctx) {
			cursor.Decode(&maxPosition)
		}
	}

	// Set position
	if playlistVideo.Position == 0 {
		playlistVideo.Position = maxPosition.MaxPosition + 1
	}

	_, err = r.db.Collection(playlistVideoCollection).InsertOne(ctx, playlistVideo)
	if err != nil {
		return model.PlaylistVideo{}, err
	}

	// Update playlist video count
	count, _ := r.CountPlaylistVideos(ctx, playlistVideo.PlaylistID.Hex())
	_ = r.UpdatePlaylistVideoCount(ctx, playlistVideo.PlaylistID.Hex(), int(count))

	return playlistVideo, nil
}

// RemoveVideoFromPlaylist removes a video from a playlist
func (r *playlistRepository) RemoveVideoFromPlaylist(ctx context.Context, playlistID, videoID string) error {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	result, err := r.db.Collection(playlistVideoCollection).DeleteOne(
		ctx,
		bson.M{
			"playlist_id": playlistObjectID,
			"video_id":    videoID,
		},
	)

	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	// Update playlist video count
	count, _ := r.CountPlaylistVideos(ctx, playlistID)
	_ = r.UpdatePlaylistVideoCount(ctx, playlistID, int(count))

	return nil
}

// UpdateVideoPosition updates a video's position in a playlist
func (r *playlistRepository) UpdateVideoPosition(ctx context.Context, playlistID, videoID string, position int) error {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	result, err := r.db.Collection(playlistVideoCollection).UpdateOne(
		ctx,
		bson.M{
			"playlist_id": playlistObjectID,
			"video_id":    videoID,
		},
		bson.M{"$set": bson.M{"position": position}},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// GetPlaylistVideos gets all videos in a playlist
func (r *playlistRepository) GetPlaylistVideos(ctx context.Context, playlistID string, opts *options.FindOptionsBuilder) ([]model.PlaylistVideo, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return nil, err
	}

	cursor, err := r.db.Collection(playlistVideoCollection).Find(ctx, bson.M{"playlist_id": playlistObjectID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var videos []model.PlaylistVideo
	if err = cursor.All(ctx, &videos); err != nil {
		return nil, err
	}

	return videos, nil
}

// CountPlaylistVideos counts videos in a playlist
func (r *playlistRepository) CountPlaylistVideos(ctx context.Context, playlistID string) (int64, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return 0, err
	}

	return r.db.Collection(playlistVideoCollection).CountDocuments(ctx, bson.M{"playlist_id": playlistObjectID})
}

// GetVideoInPlaylist gets a specific video in a playlist
func (r *playlistRepository) GetVideoInPlaylist(ctx context.Context, playlistID, videoID string) (model.PlaylistVideo, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return model.PlaylistVideo{}, err
	}

	var playlistVideo model.PlaylistVideo
	err = r.db.Collection(playlistVideoCollection).FindOne(
		ctx,
		bson.M{
			"playlist_id": playlistObjectID,
			"video_id":    videoID,
		},
	).Decode(&playlistVideo)

	if err != nil {
		return model.PlaylistVideo{}, err
	}

	return playlistVideo, nil
}

// GetPlaylistVideoByID gets a playlist video by its ID
func (r *playlistRepository) GetPlaylistVideoByID(ctx context.Context, playlistVideoID string) (*model.PlaylistVideo, error) {
	playlistVideoObjectID, err := bson.ObjectIDFromHex(playlistVideoID)
	if err != nil {
		return nil, err
	}

	var playlistVideo model.PlaylistVideo
	err = r.db.Collection(playlistVideoCollection).FindOne(
		ctx,
		bson.M{"_id": playlistVideoObjectID},
	).Decode(&playlistVideo)

	if err != nil {
		return nil, err
	}

	return &playlistVideo, nil
}

// BatchAddVideosToPlaylist adds multiple videos to a playlist
func (r *playlistRepository) BatchAddVideosToPlaylist(ctx context.Context, playlistID string, listReels []model.ReelResponse, addedBy string) ([]model.PlaylistVideo, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return nil, err
	}

	var existingVideos []model.PlaylistVideo
	existingCursor, err := r.db.Collection(playlistVideoCollection).Find(
		ctx,
		bson.M{"playlist_id": playlistObjectID},
		options.Find().SetProjection(bson.M{"video_id": 1}),
	)
	if err == nil {
		defer existingCursor.Close(ctx)
		for existingCursor.Next(ctx) {
			var video model.PlaylistVideo
			if err := existingCursor.Decode(&video); err == nil {
				existingVideos = append(existingVideos, video)
			}
		}
	}

	existingVideoIDs := make(map[string]bool)
	for _, video := range existingVideos {
		existingVideoIDs[video.VideoID] = true
	}

	var filteredVideo []model.ReelResponse
	for _, video := range listReels {
		if !existingVideoIDs[video.ID] {
			filteredVideo = append(filteredVideo, video)
		}
	}

	if len(filteredVideo) == 0 {
		return []model.PlaylistVideo{}, nil
	}

	var maxPosition struct {
		MaxPosition int `bson:"max_position"`
	}

	pipeline := []bson.M{
		{"$match": bson.M{"playlist_id": playlistObjectID}},
		{"$group": bson.M{"_id": nil, "max_position": bson.M{"$max": "$position"}}},
	}

	cursor, err := r.db.Collection(playlistVideoCollection).Aggregate(ctx, pipeline)
	if err == nil {
		defer cursor.Close(ctx)
		if cursor.Next(ctx) {
			cursor.Decode(&maxPosition)
		}
	}

	// Prepare documents
	var videos []interface{}
	var playlistVideos []model.PlaylistVideo

	for i, video := range filteredVideo {
		playlistVideo := model.PlaylistVideo{
			ID:             bson.NewObjectID(),
			PlaylistID:     playlistObjectID,
			VideoID:        video.ID,
			VideoTitle:     video.Title,
			VideoThumbnail: video.Thumbnail.URL,
			VideoDuration:  video.Media[0].Duration,
			Position:       maxPosition.MaxPosition + i + 1,
			AddedBy:        addedBy,
			AddedAt:        time.Now(),
		}

		videos = append(videos, playlistVideo)
		playlistVideos = append(playlistVideos, playlistVideo)
	}

	_, err = r.db.Collection(playlistVideoCollection).InsertMany(ctx, videos)
	if err != nil {
		return nil, err
	}

	count, _ := r.CountPlaylistVideos(ctx, playlistID)
	_ = r.UpdatePlaylistVideoCount(ctx, playlistID, int(count))

	return playlistVideos, nil
}

func (r *playlistRepository) UpdatePlaylistData(ctx context.Context, playlistID string, listReels []model.ReelResponse, addedBy string) ([]model.PlaylistVideo, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return nil, err
	}

	var (
		existingVideos      []model.PlaylistVideo
		currentVideos       []model.PlaylistVideo
		videosToInsert      []interface{}
		finalPlaylistVideos []model.PlaylistVideo
		videosToRemove      []string
		wg                  sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		existingCursor, err := r.db.Collection(playlistVideoCollection).Find(
			ctx,
			bson.M{"playlist_id": playlistObjectID},
			options.Find().SetProjection(bson.M{"video_id": 1}),
		)
		if err == nil {
			defer existingCursor.Close(ctx)
			for existingCursor.Next(ctx) {
				var video model.PlaylistVideo
				if err := existingCursor.Decode(&video); err == nil {
					existingVideos = append(existingVideos, video)
				}
			}
		}
	}()
	go func() {
		defer wg.Done()
		currentCursor, err := r.db.Collection(playlistVideoCollection).Find(
			ctx,
			bson.M{"playlist_id": playlistObjectID},
		)
		if err == nil {
			defer currentCursor.Close(ctx)
			for currentCursor.Next(ctx) {
				var video model.PlaylistVideo
				if err := currentCursor.Decode(&video); err == nil {
					currentVideos = append(currentVideos, video)
				}
			}
		}
	}()
	wg.Wait()

	existingVideoIDs := make(map[string]bool)
	for _, video := range existingVideos {
		existingVideoIDs[video.VideoID] = true
	}

	currentVideoMap := make(map[string]model.PlaylistVideo)
	for _, video := range currentVideos {
		currentVideoMap[video.VideoID] = video
	}

	newVideoMap := make(map[string]model.ReelResponse)
	for _, video := range listReels {
		newVideoMap[video.ID] = video
	}

	for videoID := range currentVideoMap {
		if _, exists := newVideoMap[videoID]; !exists {
			videosToRemove = append(videosToRemove, videoID)
		}
	}
	for i, video := range listReels {
		position := i + 1
		if existingVideo, exists := currentVideoMap[video.ID]; exists {
			filter := bson.M{
				"playlist_id": playlistObjectID,
				"video_id":    video.ID,
			}
			update := bson.M{
				"$set": bson.M{
					"video_title":     video.Title,
					"video_thumbnail": video.Thumbnail.URL,
					"video_duration":  video.Media[0].Duration,
					"position":        position,
					"updated_at":      time.Now(),
				},
			}

			_, err := r.db.Collection(playlistVideoCollection).UpdateOne(ctx, filter, update)
			if err != nil {
				return nil, err
			}

			updatedVideo := existingVideo
			updatedVideo.Position = position
			updatedVideo.VideoTitle = video.Title
			updatedVideo.VideoThumbnail = video.Thumbnail.URL
			updatedVideo.VideoDuration = video.Media[0].Duration
			finalPlaylistVideos = append(finalPlaylistVideos, updatedVideo)
		} else {
			playlistVideo := model.PlaylistVideo{
				ID:             bson.NewObjectID(),
				PlaylistID:     playlistObjectID,
				VideoID:        video.ID,
				VideoTitle:     video.Title,
				VideoThumbnail: video.Thumbnail.URL,
				VideoDuration:  video.Media[0].Duration,
				Position:       position,
				AddedBy:        addedBy,
				AddedAt:        time.Now(),
			}

			videosToInsert = append(videosToInsert, playlistVideo)
			finalPlaylistVideos = append(finalPlaylistVideos, playlistVideo)
		}
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		if len(videosToInsert) > 0 {
			_, err = r.db.Collection(playlistVideoCollection).InsertMany(ctx, videosToInsert)
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		if len(videosToRemove) > 0 {
			_, err = r.db.Collection(playlistVideoCollection).DeleteMany(
				ctx,
				bson.M{
					"playlist_id": playlistObjectID,
					"video_id":    bson.M{"$in": videosToRemove},
				},
			)
			if err != nil {
				return
			}
		}
	}()
	wg.Wait()

	return finalPlaylistVideos, nil
}

// BatchRemoveVideosFromPlaylist removes multiple videos from a playlist
func (r *playlistRepository) BatchRemoveVideosFromPlaylist(ctx context.Context, playlistID string, videoIDs []string) error {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	_, err = r.db.Collection(playlistVideoCollection).DeleteMany(
		ctx,
		bson.M{
			"playlist_id": playlistObjectID,
			"video_id":    bson.M{"$in": videoIDs},
		},
	)

	if err != nil {
		return err
	}

	// Update playlist video count
	count, _ := r.CountPlaylistVideos(ctx, playlistID)
	_ = r.UpdatePlaylistVideoCount(ctx, playlistID, int(count))

	return nil
}

// ReorderPlaylistVideos reorders videos in a playlist
func (r *playlistRepository) ReorderPlaylistVideos(ctx context.Context, playlistID string, videoPositions []model.UpdateVideoPositionArgs) error {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	// Create a bulk operation
	models := []mongo.WriteModel{}

	for _, vp := range videoPositions {
		model := mongo.NewUpdateOneModel().
			SetFilter(bson.M{
				"playlist_id": playlistObjectID,
				"video_id":    vp.VideoID,
			}).
			SetUpdate(bson.M{"$set": bson.M{"position": vp.Position}})

		models = append(models, model)
	}

	_, err = r.db.Collection(playlistVideoCollection).BulkWrite(ctx, models)
	return err
}

// GetPlaylistStats gets playlist stats
func (r *playlistRepository) GetPlaylistStats(ctx context.Context, playlistID string) (model.PlaylistStats, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return model.PlaylistStats{}, err
	}

	var stats model.PlaylistStats
	err = r.db.Collection(playlistStatsCollection).FindOne(ctx, bson.M{"playlist_id": playlistObjectID}).Decode(&stats)
	if err != nil {
		return model.PlaylistStats{}, err
	}

	return stats, nil
}

// UpdatePlaylistStats updates playlist stats
func (r *playlistRepository) UpdatePlaylistStats(ctx context.Context, playlistID string, update bson.M) error {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return err
	}

	update["updated_at"] = time.Now()

	result, err := r.db.Collection(playlistStatsCollection).UpdateOne(
		ctx,
		bson.M{"playlist_id": playlistObjectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// IncPlaylistStats increments playlist stats
func (r *playlistRepository) IncPlaylistStats(ctx context.Context, playlistID string, inc bson.M) (model.PlaylistStats, error) {
	playlistObjectID, err := bson.ObjectIDFromHex(playlistID)
	if err != nil {
		return model.PlaylistStats{}, err
	}

	opts := options.FindOneAndUpdate()
	opts.SetReturnDocument(options.After)
	opts.SetUpsert(true)

	var stats model.PlaylistStats
	update := bson.M{
		"$inc": inc,
		"$set": bson.M{"updated_at": time.Now()},
		"$setOnInsert": bson.M{
			"playlist_id": playlistObjectID,
			"created_at":  time.Now(),
		},
	}

	res := r.db.Collection(playlistStatsCollection).FindOneAndUpdate(
		ctx,
		bson.M{"playlist_id": playlistObjectID},
		update,
		opts,
	)

	if res.Err() != nil {
		return model.PlaylistStats{}, res.Err()
	}

	if err := res.Decode(&stats); err != nil {
		return model.PlaylistStats{}, err
	}

	return stats, nil
}

// GetDashboardPlaylistStats gets dashboard stats for playlists
func (r *playlistRepository) GetDashboardPlaylistStats(ctx context.Context) (model.DashboardPlaylistStats, error) {
	var stats model.DashboardPlaylistStats

	// Get total playlists
	totalPlaylists, err := r.CountPlaylists(ctx, bson.M{})
	if err == nil {
		stats.TotalPlaylists = totalPlaylists
	}

	// Get active playlists
	activePlaylists, err := r.CountPlaylists(ctx, bson.M{"status": model.PlaylistStatusActive})
	if err == nil {
		stats.ActivePlaylists = activePlaylists
	}

	// Get public playlists
	publicPlaylists, err := r.CountPlaylists(ctx, bson.M{"visibility": model.PlaylistVisibilityPublic})
	if err == nil {
		stats.PublicPlaylists = publicPlaylists
	}

	// Get private playlists
	privatePlaylists, err := r.CountPlaylists(ctx, bson.M{"visibility": model.PlaylistVisibilityPrivate})
	if err == nil {
		stats.PrivatePlaylists = privatePlaylists
	}

	// Get playlists created today
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	playlistsToday, err := r.CountPlaylists(ctx, bson.M{
		"created_at": bson.M{
			"$gte": today,
			"$lt":  tomorrow,
		},
	})
	if err == nil {
		stats.PlaylistsCreatedToday = playlistsToday
	}

	// Get total videos in all playlists
	pipeline := []bson.M{
		{"$group": bson.M{"_id": nil, "total_videos": bson.M{"$sum": "$video_count"}}},
	}

	cursor, err := r.db.Collection(playlistCollection).Aggregate(ctx, pipeline)
	if err == nil {
		defer cursor.Close(ctx)
		var result struct {
			TotalVideos int64 `bson:"total_videos"`
		}
		if cursor.Next(ctx) {
			cursor.Decode(&result)
			stats.TotalVideos = result.TotalVideos
		}
	}

	// Get total views and likes from stats
	statsPipeline := []bson.M{
		{"$group": bson.M{
			"_id":         nil,
			"total_views": bson.M{"$sum": "$total_views"},
			"total_likes": bson.M{"$sum": "$total_likes"},
		}},
	}

	statsCursor, err := r.db.Collection(playlistStatsCollection).Aggregate(ctx, statsPipeline)
	if err == nil {
		defer statsCursor.Close(ctx)
		var statsResult struct {
			TotalViews int64 `bson:"total_views"`
			TotalLikes int64 `bson:"total_likes"`
		}
		if statsCursor.Next(ctx) {
			statsCursor.Decode(&statsResult)
			stats.TotalViews = statsResult.TotalViews
			stats.TotalLikes = statsResult.TotalLikes
		}
	}

	return stats, nil
}

// UpdatePlaylistVideoCount updates the video count of a playlist
func (r *playlistRepository) UpdatePlaylistVideoCount(ctx context.Context, playlistID string, count int) error {
	return r.UpdatePlaylist(ctx, playlistID, bson.M{"video_count": count})
}

// GetPlaylistsByVideoID gets all playlists that contain a specific video
func (r *playlistRepository) GetPlaylistsByVideoID(ctx context.Context, videoID string) ([]model.Playlist, error) {
	pipeline := []bson.M{
		{
			"$match": bson.M{"video_id": videoID},
		},
		{
			"$lookup": bson.M{
				"from":         playlistCollection,
				"localField":   "playlist_id",
				"foreignField": "_id",
				"as":           "playlist",
			},
		},
		{
			"$unwind": "$playlist",
		},
		{
			"$match": bson.M{"playlist.status": bson.M{"$ne": model.PlaylistStatusDeleted}},
		},
		{
			"$replaceRoot": bson.M{"newRoot": "$playlist"},
		},
	}

	cursor, err := r.db.Collection(playlistVideoCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var playlists []model.Playlist
	if err = cursor.All(ctx, &playlists); err != nil {
		return nil, err
	}

	return playlists, nil
}
