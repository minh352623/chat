package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/service/peertube"
	redisService "ecom/internal/service/redis"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/internal/vo"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"time"

	"log/slog"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	reelCollection              = "reels"
	pendingReelCollection       = "reels_pending_status"
	reelStatsCollection         = "reel_stats"
	reelSearchHistoryCollection = "reel_search_history"
	reelScheduleCollection      = "reel_schedules"
	//commentCollection            = "comments"
)

type IReelRepository interface {
	CountWithFilter(ctx context.Context, filter bson.M) (int64, error)
	CreateReelBaseInfo(ctx context.Context, reelInfo model.ReelBaseInfo) (model.ReelBaseInfo, error)
	CreateReelBaseStats(ctx context.Context, stats model.ReelBaseStats) (model.ReelBaseStats, error)
	UpdateReelBaseStats(ctx context.Context, stats model.ReelBaseStats) error
	IncReelBaseStats(ctx context.Context, reelID string, inc bson.M) (model.ReelBaseStats, error)
	UpdateReelApprovingStatus(ctx context.Context, reelID string, status model.ReelApprovingStatus) error
	NewApprovedReelRecord(ctx context.Context, args model.ApprovedReelsBaseInfo) (model.ApprovedReelsBaseInfo, error)
	UpdateOneByID(ctx context.Context, reelArgs model.ReelBaseInfo) error
	FindOneByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseInfo, error)
	FindOnePendingByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseInfo, error)
	FindPendingReelsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error)
	CountPendingReels(ctx context.Context, filter bson.M) (int64, error)
	GetUniqueCrawlerIDsFromPendingReels(ctx context.Context) ([]string, error)
	FindReelsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error)
	CountReels(ctx context.Context, filter bson.M) (int64, error)
	GetTotalComments(ctx context.Context, reelID string) (int64, error)
	UpdateReelByID(ctx context.Context, reelID string, reelInfo model.ReelBaseInfo) error
	UpdateReelPlatformsByIDs(ctx context.Context, reelIDs []string, platforms []string) error
	FindManyWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error)
	DeleteReel(ctx context.Context, reelResponse model.ReelBaseInfo, userID string) error
	DetailVideoFromPeerTubeByUUID(ctx context.Context, id string, userMapping *model.PeerTubeUserMapping) (*model.VideoDetailsResponse, error)
	GetReelResponseFromPeerTube(ctx context.Context, reelID string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelResponse, error)
	CountUnreadComments(ctx context.Context, reelID string, userID *string) (int64, int64, error)
	MarkCommentNotificationAsRead(ctx context.Context, commentIDs []int, userID string) error
	MarkAllReelNotificationsAsRead(ctx context.Context, reelID string, userID string) (int64, error)
	ListCommentNotificationByCommentIds(ctx context.Context, commentIds []int, userID string) ([]model.ReelNotification, error)
	UserIsLikeVideo(ctx context.Context, id string, userID string) (bool, error)
	UserIsLikeVideos(ctx context.Context, ids []string, userID string) (map[string]bool, error)
	StatsReelByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseStats, error)
	GetReelResponseFromDB(ctx context.Context, reelID string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelResponse, error)
	GetReelsResponseFromDB(ctx context.Context, reelIDs []string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) ([]*model.ReelResponse, error)
	GetReelsFromDBWithCursor(ctx context.Context, params model.ReelCursorParams, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelCursorResponse, error)
	GetPublishedReelStatsFromDB(ctx context.Context, reelBaseInfo model.ReelBaseInfo, userID *string) (*model.ReelResponse, error)
	StatsReelsByIDs(ctx context.Context, reelIDs []string, filter *bson.M) ([]model.ReelBaseStats, error)

	// Reel Schedule
	CreateReelSchedule(ctx context.Context, schedule model.ReelSchedule) (model.ReelSchedule, error)
	UpdateReelSchedule(ctx context.Context, scheduleID bson.ObjectID, update bson.M) error
	UpdateReelScheduleByReelID(ctx context.Context, reelID string, update bson.M) error
	DeleteReelSchedule(ctx context.Context, scheduleID bson.ObjectID) error
	FindReelScheduleByID(ctx context.Context, scheduleID bson.ObjectID) (model.ReelSchedule, error)
	FindReelSchedules(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelSchedule, error)
	CountReelSchedules(ctx context.Context, filter bson.M) (int64, error)
	UpdateReelImportSchedule(ctx context.Context, scheduleID bson.ObjectID, update bson.M) error
	UpdatePendingReelForDashboard(ctx context.Context, reelTmpID string, reelBaseInfo model.ReelBaseInfo) error
	CreateReelBaseInfoPendingRecord(ctx context.Context, reelBaseInfo model.ReelBaseInfo) (model.ReelBaseInfo, error)
	FindReelScheduleByReelID(ctx context.Context, reelID string) (model.ReelSchedule, error)

	// Enhanced stats methods
	GetTotalCommentsForAllReels(ctx context.Context) (int64, error)
	CountReelsByTypeAndStatus(ctx context.Context, reelType string, status string, startDate, endDate time.Time, filter bson.M) (int64, error)
	CountScheduledReels(ctx context.Context, status string, startDate, endDate time.Time, userID string) (int64, error)
	CountReelsByStatus(ctx context.Context, status string, startDate, endDate time.Time, userID string, filter bson.M) (int64, error)
	GetMostUsedTags(ctx context.Context, limit int, startDate, endDate time.Time) ([]model.TagStats, error)
	GetAverageVideoDuration(ctx context.Context, startDate, endDate time.Time) (float64, error)
	CountReelsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetActiveUsersCount(ctx context.Context, period string) (int64, error)
	GetNewUsersCount(ctx context.Context, period string) (int64, error)
	GetAverageWatchTime(ctx context.Context) (float64, error)
	GetTotalViewsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetTotalLikesByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetTotalCommentsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetTotalSharesByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetActiveUsersCountByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetRecentReelsWithEngagement(ctx context.Context, startDate time.Time, limit int) ([]model.ReelEngagementData, error)
	GetReelViewsByDateRange(ctx context.Context, reelID string, startDate, endDate time.Time) (int64, error)
	GetTrendingTags(ctx context.Context, startDate time.Time, limit int) ([]model.TagData, error)
	GetTopContributors(ctx context.Context, startDate time.Time, limit int) ([]model.ContributorData, error)
	GetTopReelsByMetric(ctx context.Context, metric string, startDate time.Time, limit int) ([]model.ReelMetricData, error)
}

type reelRepository struct {
	db           *mongo.Database
	userRepo     IUserRepository
	redisService redisService.IRedisService
}

func NewReelRepo(db *mongo.Database, userRepo IUserRepository, redisService redisService.IRedisService) IReelRepository {
	return &reelRepository{
		db:           db,
		userRepo:     userRepo,
		redisService: redisService,
	}
}

const (
	DefaultLimit  = 10
	DefaultSort   = "created_at"
	DefaultSorted = model.ReelSortedDESC
)

func (reel *reelRepository) StatsReelsByIDs(ctx context.Context, reelIDs []string, filter *bson.M) ([]model.ReelBaseStats, error) {
	if len(reelIDs) == 0 {
		return []model.ReelBaseStats{}, nil
	}

	var results []model.ReelBaseStats
	var uncachedIDs []string
	cachedResults := make(map[string]model.ReelBaseStats)

	cacheKeys := make([]string, len(reelIDs))
	reelIDToCacheKey := make(map[string]string)
	for i, reelID := range reelIDs {
		cacheKey := fmt.Sprintf("reel_stats:%s:%v", reelID, *filter)
		cacheKeys[i] = cacheKey
		reelIDToCacheKey[reelID] = cacheKey
	}

	cachedDataList, err := reel.redisService.MGet(ctx, cacheKeys...)
	if err == nil {
		for i, cachedData := range cachedDataList {
			reelID := reelIDs[i]
			if cachedData != "" {
				var reelBaseStats model.ReelBaseStats
				if err := json.Unmarshal([]byte(cachedData), &reelBaseStats); err == nil {
					cachedResults[reelID] = reelBaseStats
				} else {
					global.Logger.Warn("Failed to deserialize cached reel stats", zap.String("reelID", reelID), zap.Error(err))
					uncachedIDs = append(uncachedIDs, reelID)
				}
			} else {
				uncachedIDs = append(uncachedIDs, reelID)
			}
		}
	} else {
		uncachedIDs = reelIDs
		global.Logger.Warn("Failed to batch get from cache", zap.Error(err))
	}

	if len(uncachedIDs) > 0 {
		cursor, err := reel.db.Collection(reelStatsCollection).Find(ctx, bson.M{"_id": bson.M{"$in": uncachedIDs}})
		if err != nil {
			return nil, fmt.Errorf("failed to find reel stats by IDs: %w", err)
		}
		defer cursor.Close(ctx)

		var dbResults []model.ReelBaseStats
		if err := cursor.All(ctx, &dbResults); err != nil {
			return nil, fmt.Errorf("failed to decode reel stats: %w", err)
		}

		cacheDataSet := make(map[string]string)
		for _, result := range dbResults {
			cacheKey := fmt.Sprintf("reel_stats:%s:%v", result.ReelID, *filter)
			serializedData, marshalErr := json.Marshal(result)
			if marshalErr != nil {
				global.Logger.Error("Failed to serialize reel stats for caching", zap.String("reelID", result.ReelID), zap.Error(marshalErr))
			} else {
				cacheDataSet[cacheKey] = string(serializedData)
			}
			cachedResults[result.ReelID] = result
		}

		if len(cacheDataSet) > 0 {
			if cacheErr := reel.redisService.MSet(ctx, cacheDataSet); cacheErr != nil {
				global.Logger.Error("Failed to batch cache reel stats", zap.Error(cacheErr))
			}
		}
	}

	for _, reelID := range reelIDs {
		if stats, exists := cachedResults[reelID]; exists {
			results = append(results, stats)
		}
	}

	return results, nil
}

func (r *reelRepository) CreateReelBaseInfoPendingRecord(ctx context.Context, reelBaseInfo model.ReelBaseInfo) (model.ReelBaseInfo, error) {
	if _, err := r.db.Collection(pendingReelCollection).InsertOne(ctx, reelBaseInfo); err != nil {
		return model.ReelBaseInfo{}, fmt.Errorf("failed to insert pending reel record: %w", err)
	}

	return reelBaseInfo, nil
}

func (r *reelRepository) UpdatePendingReelForDashboard(ctx context.Context, reelTmpID string, reelBaseInfo model.ReelBaseInfo) error {
	reelBaseInfo.ID = reelTmpID
	result, err := r.db.Collection(pendingReelCollection).UpdateOne(
		ctx,
		bson.M{
			"_id": reelTmpID,
		},
		bson.M{
			"$set": reelBaseInfo,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update pending reel for dashboard: %w", err)
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *reelRepository) UpdateReelImportSchedule(ctx context.Context, scheduleID bson.ObjectID, update bson.M) error {
	result, err := r.db.Collection(reelScheduleCollection).UpdateOne(
		ctx,
		bson.M{
			"_id": scheduleID,
		},
		bson.M{
			"$set": update,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update reel import schedule: %w", err)
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *reelRepository) UpdateReelApprovingStatus(ctx context.Context, reelID string, status model.ReelApprovingStatus) error {
	now := time.Now()
	result, err := r.db.Collection(reelCollection).UpdateOne(
		ctx,
		bson.M{
			"_id": reelID,
		},
		bson.M{
			"$set": bson.M{
				"approving_status": status,
				"updated_at":       now,
			},
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update reel approving status: %w", err)
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *reelRepository) ListCommentNotificationByCommentIds(ctx context.Context, commentIds []int, userID string) ([]model.ReelNotification, error) {
	cursor, err := r.db.Collection("user_notifications").Find(ctx, bson.M{
		"notification_id": bson.M{
			"$in": commentIds,
		},
		"user_id": userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find comment notifications: %w", err)
	}
	defer cursor.Close(ctx)

	var notifications []model.ReelNotification
	if err = cursor.All(ctx, &notifications); err != nil {
		return nil, fmt.Errorf("failed to decode notifications: %w", err)
	}

	return notifications, nil
}

func (r *reelRepository) MarkAllReelNotificationsAsRead(ctx context.Context, reelID string, userID string) (int64, error) {
	now := time.Now()
	result, err := r.db.Collection("user_notifications").UpdateMany(
		ctx,
		bson.M{
			"reel_id": reelID,
			"user_id": userID,
			"status":  model.NotificationStatusUnread,
		},
		bson.M{
			"$set": bson.M{
				"status":     model.NotificationStatusRead,
				"read_at":    now,
				"updated_at": now,
			},
		},
	)

	if err != nil {
		return 0, fmt.Errorf("failed to mark all reel notifications as read: %w", err)
	}

	return result.ModifiedCount, nil
}

func (r *reelRepository) MarkCommentNotificationAsRead(ctx context.Context, commentIDs []int, userID string) error {
	now := time.Now()
	result, err := r.db.Collection("user_notifications").UpdateOne(
		ctx,
		bson.M{
			"notification_id": bson.M{
				"$in": commentIDs,
			},
			"user_id": userID,
			"status":  model.NotificationStatusUnread,
		},
		bson.M{
			"$set": bson.M{
				"status":     model.NotificationStatusRead,
				"read_at":    now,
				"updated_at": now,
			},
		},
	)

	if err != nil {
		return fmt.Errorf("failed to mark comment notification as read: %w", err)
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *reelRepository) CreateReelBaseInfo(ctx context.Context, reelInfo model.ReelBaseInfo) (model.ReelBaseInfo, error) {
	opts := options.FindOneAndUpdate()
	opts.SetReturnDocument(options.After)
	opts.SetUpsert(true)

	var updatedReel model.ReelBaseInfo
	updateDoc := bson.M{"$set": reelInfo}
	res := r.db.Collection(reelCollection).FindOneAndUpdate(ctx, bson.M{"_id": reelInfo.ID}, updateDoc, opts)
	if res.Err() != nil {
		return model.ReelBaseInfo{}, fmt.Errorf("failed to create or update reel base info: %w", res.Err())
	}

	if err := res.Decode(&updatedReel); err != nil {
		return model.ReelBaseInfo{}, fmt.Errorf("failed to decode updated reel base info: %w", err)
	}

	return updatedReel, nil
}

func (r *reelRepository) CreateReelBaseStats(ctx context.Context, stats model.ReelBaseStats) (model.ReelBaseStats, error) {
	opts := options.FindOneAndUpdate()
	opts.SetReturnDocument(options.After)
	opts.SetUpsert(true) // Create if doesn't exist

	var updatedStats model.ReelBaseStats
	updateDoc := bson.M{"$set": stats}
	res := r.db.Collection(reelStatsCollection).FindOneAndUpdate(ctx, bson.M{"_id": stats.ReelID}, updateDoc, opts)
	if res.Err() != nil {
		return model.ReelBaseStats{}, fmt.Errorf("failed to create or update reel base stats: %w", res.Err())
	}

	if err := res.Decode(&updatedStats); err != nil {
		return model.ReelBaseStats{}, fmt.Errorf("failed to decode updated reel base stats: %w", err)
	}

	cacheKey := fmt.Sprintf("reel_stats:%s:%v", stats.ReelID, &bson.M{})
	serializedData, marshalErr := json.Marshal(updatedStats)
	if marshalErr != nil {
		slog.Error("failed to serialize reel stats for caching",
			"reel_id", stats.ReelID,
			"error", marshalErr,
		)
	} else {
		if cacheErr := r.redisService.Set(ctx, cacheKey, string(serializedData), 0); cacheErr != nil {
			slog.Error("failed to cache reel stats",
				"reel_id", stats.ReelID,
				"error", cacheErr,
			)
		}
	}

	return updatedStats, nil
}

func (r *reelRepository) UpdateReelBaseStats(ctx context.Context, stats model.ReelBaseStats) error {
	_, err := r.db.Collection(reelStatsCollection).UpdateOne(
		ctx,
		bson.M{"_id": stats.ReelID},
		bson.M{
			"$set": bson.M{
				"likes":          stats.Likes,
				"dislikes":       stats.Dislikes,
				"views":          stats.Views,
				"total_comments": stats.TotalComments,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to update reel base stats: %w", err)
	}

	cacheKey := fmt.Sprintf("reel_stats:%s:%v", stats.ReelID, &bson.M{})
	if err := r.redisService.Del(ctx, cacheKey); err != nil {
		slog.Error("failed to delete reel stats cache", "reel_id", stats.ReelID, "error", err)
	}
	return nil
}

func (r *reelRepository) IncReelBaseStats(ctx context.Context, reelID string, inc bson.M) (model.ReelBaseStats, error) {
	opts := options.FindOneAndUpdate()
	opts.SetReturnDocument(options.After)
	opts.SetUpsert(true)

	var updatedStats model.ReelBaseStats
	updateDoc := bson.M{"$inc": inc}
	res := r.db.Collection(reelStatsCollection).FindOneAndUpdate(ctx, bson.M{"_id": reelID}, updateDoc, opts)
	if res.Err() != nil {
		return model.ReelBaseStats{}, fmt.Errorf("failed to increment reel base stats: %w", res.Err())
	}

	if err := res.Decode(&updatedStats); err != nil {
		return model.ReelBaseStats{}, fmt.Errorf("failed to decode updated stats: %w", err)
	}

	cacheKey := fmt.Sprintf("reel_stats:%s:%v", reelID, &bson.M{})
	serializedData, marshalErr := json.Marshal(updatedStats)
	if marshalErr != nil {
		slog.Error("failed to serialize reel stats for caching", "reel_id", reelID, "error", marshalErr)
	} else {
		if cacheErr := r.redisService.Set(ctx, cacheKey, string(serializedData), 0); cacheErr != nil {
			slog.Error("failed to cache reel stats", "reel_id", reelID, "error", cacheErr)
		}
	}

	return updatedStats, nil
}

func (r *reelRepository) CountUnreadComments(ctx context.Context, reelID string, userID *string) (int64, int64, error) {
	if userID == nil {
		return 0, 0, fmt.Errorf("userID is nil")
	}

	filterUnreadComments := bson.M{
		"$and": []bson.M{
			{
				"$or": []bson.M{
					{"user_id": *userID},
				},
			},
			{"reel_id": reelID},
			{"status": bson.M{"$eq": "unread"}},
		},
	}

	opts := options.Find().SetSort(bson.M{"created_at": 1})
	cursor, err := r.db.Collection("user_notifications").Find(ctx, filterUnreadComments, opts)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to find unread comments: %w", err)
	}
	defer cursor.Close(ctx)

	var notifications []model.ReelNotification
	if err := cursor.All(ctx, &notifications); err != nil {
		return 0, 0, fmt.Errorf("failed to decode notifications: %w", err)
	}

	totalUnread := int64(len(notifications))
	var oldestUnreadID int64

	if len(notifications) > 0 {
		if val, ok := notifications[0].NotificationID.(string); ok {
			if id, err := strconv.ParseInt(val, 10, 64); err == nil {
				oldestUnreadID = id
			}
		} else if val, ok := notifications[0].NotificationID.(int); ok {
			oldestUnreadID = int64(val)
		} else if val, ok := notifications[0].NotificationID.(int64); ok {
			oldestUnreadID = val
		}

		for _, notifyMsg := range notifications {
			if reflect.TypeOf(notifyMsg.NotificationID) == reflect.TypeOf("") {
				if totalUnread > 0 {
					totalUnread -= 1
				}
			}
		}
	}

	return totalUnread, oldestUnreadID, nil
}

func (r *reelRepository) GetReelResponseFromPeerTube(ctx context.Context, reelID string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelResponse, error) {
	cachedReelResponse := &model.ReelResponse{}
	if err := reels.ReelCacheService().GetCachedReelResponse(ctx, reelID, cachedReelResponse); err == nil {
		return cachedReelResponse, nil
	}

	var (
		videoDetails          *model.VideoDetailsResponse
		isLike                bool
		totalUnreadComments   int64
		oldestUnreadCommentID int64
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromPeerTube - DetailVideoFromPeerTubeByUUID", "err", rec)
			}
		}()
		var err error
		videoDetails, err = r.DetailVideoFromPeerTubeByUUID(gCtx, reelID, userMapping)
		if err != nil {
			return fmt.Errorf("failed to get video details: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromPeerTube - UserIsLikeVideo", "err", rec)
			}
		}()
		if userID != nil {
			var err error
			isLike, err = r.UserIsLikeVideo(gCtx, reelID, *userID)
			if err != nil {
				return fmt.Errorf("failed to check if user likes video: %w", err)
			}
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromPeerTube - CountUnreadComments", "err", rec)
			}
		}()
		if userMapping != nil {
			var err error
			totalUnreadComments, oldestUnreadCommentID, err = r.CountUnreadComments(gCtx, reelID, userID)
			if err != nil {
				return fmt.Errorf("failed to count unread comments: %w", err)
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	if videoDetails == nil {
		return nil, fmt.Errorf("video details not found for reelID: %s", reelID)
	}

	allowedComment := videoDetails.CommentsPolicy.ID == 1

	downloadURL := ""
	if len(videoDetails.StreamingPlaylists) > 0 && len(videoDetails.StreamingPlaylists[0].Files) > 0 {
		downloadURL = videoDetails.StreamingPlaylists[0].Files[0].FileDownloadURL
	}

	reelResponse := &model.ReelResponse{
		ReelBaseInfo: model.ReelBaseInfo{
			ApprovingStatus:    model.ReelApprovingStatusPending,
			ID:                 videoDetails.UUID,
			Title:              videoDetails.Name,
			Description:        videoDetails.Support,
			Content:            videoDetails.Description,
			Tags:               videoDetails.Tags,
			IsAllowComment:     allowedComment,
			Type:               model.PostReelType,
			Status:             model.Published,
			CreatedAt:          videoDetails.CreatedAt,
			UpdatedAt:          videoDetails.UpdatedAt,
			NotificationStatus: model.NotificationSendStatusSent,
			Media: []model.Media{
				{
					URL:         videoDetails.PlaylistURL,
					Type:        "video",
					Duration:    &videoDetails.Duration,
					Poster:      fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.PreviewPath),
					DownloadURL: downloadURL,
				},
			},
			Thumbnail: model.Media{
				URL:  fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.ThumbnailPath),
				Type: "image",
			},
		},
		Likes:         videoDetails.Likes,
		TotalComments: videoDetails.Comments,
		Dislikes:      videoDetails.Dislikes,
		Views:         videoDetails.Views,
		Liked:         isLike,
	}

	if videoDetails.Privacy.ID == int(model.PTPublic) {
		reelResponse.ReelBaseInfo.ApprovingStatus = model.ReelApprovingStatusApproved
	} else if videoDetails.Privacy.ID == int(model.PTUnlisted) {
		reelResponse.ReelBaseInfo.ApprovingStatus = model.ReelApprovingStatusPending
	} else if videoDetails.Privacy.ID == int(model.PTInternal) {
		reelResponse.ReelBaseInfo.Status = model.Draft
	} else if videoDetails.Privacy.ID == int(model.PTPrivate) {
		reelResponse.ReelBaseInfo.ApprovingStatus = model.ReelApprovingStatusRejected
	}

	reelResponse.TotalUnreadComments = totalUnreadComments
	reelResponse.OldestUnreadComment = &oldestUnreadCommentID

	ownerMapping, err := peertube.PeerTubeService().FindUserMappingByAccountID(ctx, videoDetails.Account.ID)

	if err != nil {
		_ = reels.ReelCacheService().CacheReelResponse(ctx, reelID, reelResponse)
		return reelResponse, nil
	} else {
		owner, err := user.UserService().GetUserByID(ctx, ownerMapping.UserID, apiKey)
		if err == nil {
			reelResponse.ReelBaseInfo.OwnerID = owner.ID.String()
			reelResponse.Owner = &model.AuthorBaseInfoDto{
				ID:        owner.ID,
				Email:     owner.Email,
				FirstName: owner.FirstName,
				LastName:  owner.LastName,
				Avatar:    owner.Avatar,
			}

			if len(videoDetails.Account.Avatar) > 0 {
				reelResponse.Owner.Avatar = videoDetails.Account.Avatar[0].FileURL
			}
		} else {
			fmt.Errorf("failed to get owner: %w", err)
		}
	}

	_ = reels.ReelCacheService().CacheReelResponse(ctx, reelID, reelResponse)

	return reelResponse, nil
}

func (r *reelRepository) GetReelResponseFromDB(ctx context.Context, reelID string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelResponse, error) {
	cachedReelResponse := &model.ReelResponse{}
	if err := reels.ReelCacheService().GetCachedReelResponse(ctx, reelID, cachedReelResponse); err == nil {
		return cachedReelResponse, nil
	}

	var (
		videoDetails          model.ReelBaseInfo
		reelStats             model.ReelBaseStats
		isLike                bool
		totalUnreadComments   int64
		oldestUnreadCommentID int64
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - StatsReelByID", "err", rec)
			}
		}()
		var err error
		reelStats, err = r.StatsReelByID(gCtx, reelID, &bson.M{})
		if err != nil {
			return fmt.Errorf("failed to get reel stats: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - FindOneByID", "err", rec)
			}
		}()
		var err error
		videoDetails, err = r.FindOneByID(gCtx, reelID, &bson.M{})
		if err != nil {
			return fmt.Errorf("failed to find reel by ID: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - UserIsLikeVideo", "err", rec)
			}
		}()
		if userID != nil {
			var err error
			isLike, err = r.UserIsLikeVideo(gCtx, reelID, *userID)
			if err != nil {
				return fmt.Errorf("failed to check if user likes video: %w", err)
			}
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - CountUnreadComments", "err", rec)
			}
		}()
		if userMapping != nil {
			var err error
			totalUnreadComments, oldestUnreadCommentID, err = r.CountUnreadComments(gCtx, reelID, userID)
			if err != nil {
				return fmt.Errorf("failed to count unread comments: %w", err)
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	reelResponse := &model.ReelResponse{
		ReelBaseInfo: model.ReelBaseInfo{
			ApprovingStatus:    videoDetails.ApprovingStatus,
			ID:                 reelID,
			OwnerID:            videoDetails.OwnerID,
			Title:              videoDetails.Title,
			Description:        videoDetails.Description,
			Content:            videoDetails.Content,
			Tags:               videoDetails.Tags,
			Categories:         videoDetails.Categories,
			IsAllowComment:     videoDetails.IsAllowComment,
			Type:               videoDetails.Type,
			Status:             videoDetails.Status,
			CreatedAt:          videoDetails.CreatedAt,
			UpdatedAt:          videoDetails.UpdatedAt,
			NotificationStatus: model.NotificationSendStatusSent,
			Media:              videoDetails.Media,
			Thumbnail:          videoDetails.Thumbnail,
			ScheduledAt:        videoDetails.ScheduledAt,
			Platforms:          videoDetails.Platforms,
			PeerTubeVideoUUID:  videoDetails.PeerTubeVideoUUID,
		},
		Likes:               reelStats.Likes,
		TotalComments:       reelStats.TotalComments,
		Dislikes:            reelStats.Dislikes,
		Views:               reelStats.Views,
		Liked:               isLike,
		TotalUnreadComments: totalUnreadComments,
		OldestUnreadComment: &oldestUnreadCommentID,
	}

	if videoDetails.OwnerID != "" {
		var owner *vo.UserDto
		var err error
		if videoDetails.IsInternalOwner != nil && *videoDetails.IsInternalOwner {
			internalOwner, err := r.userRepo.FindByID(ctx, videoDetails.OwnerID)
			if err == nil {
				owner = &vo.UserDto{
					ID:        uuid.MustParse(internalOwner.ID),
					Email:     internalOwner.Email,
					FirstName: internalOwner.FirstName,
					LastName:  internalOwner.LastName,
					CreatedAt: internalOwner.CreatedAt,
					UpdatedAt: internalOwner.UpdatedAt,
					Avatar:    internalOwner.Avatar,
				}
			}
		} else {
			if apiKey != "" {
				owner, err = user.UserService().GetUserByID(ctx, videoDetails.OwnerID, apiKey)
			}
		}
		if err != nil {
			slog.Warn("failed to fetch owner details", "owner_id", videoDetails.OwnerID, "error", err)
		}
		if owner != nil {
			reelResponse.OwnerID = owner.ID.String()
			reelResponse.Owner = &model.AuthorBaseInfoDto{
				ID:        owner.ID,
				Email:     owner.Email,
				FirstName: owner.FirstName,
				LastName:  owner.LastName,
				Avatar:    owner.Avatar,
			}
		}
	}

	_ = reels.ReelCacheService().CacheReelResponse(ctx, reelID, reelResponse)

	return reelResponse, nil
}

func (r *reelRepository) GetReelInfoFromDB(ctx context.Context, reelID string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelResponse, error) {
	cachedReelResponse := &model.ReelResponse{}
	if err := reels.ReelCacheService().GetCachedReelResponse(ctx, reelID, cachedReelResponse); err == nil {
		return cachedReelResponse, nil
	}

	var (
		videoDetails          model.ReelBaseInfo
		isLike                bool
		totalUnreadComments   int64
		oldestUnreadCommentID int64
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - FindOneByID", "err", rec)
			}
		}()
		var err error
		videoDetails, err = r.FindOneByID(gCtx, reelID, &bson.M{})
		if err != nil {
			return fmt.Errorf("failed to find reel by ID: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - UserIsLikeVideo", "err", rec)
			}
		}()
		if userID != nil {
			var err error
			isLike, err = r.UserIsLikeVideo(gCtx, reelID, *userID)
			if err != nil {
				return fmt.Errorf("failed to check if user likes video: %w", err)
			}
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetReelResponseFromDB - CountUnreadComments", "err", rec)
			}
		}()
		if userMapping != nil {
			var err error
			totalUnreadComments, oldestUnreadCommentID, err = r.CountUnreadComments(gCtx, reelID, userID)
			if err != nil {
				return fmt.Errorf("failed to count unread comments: %w", err)
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	reelResponse := &model.ReelResponse{
		ReelBaseInfo: model.ReelBaseInfo{
			ApprovingStatus:    videoDetails.ApprovingStatus,
			ID:                 reelID,
			OwnerID:            videoDetails.OwnerID,
			Title:              videoDetails.Title,
			Description:        videoDetails.Description,
			Content:            videoDetails.Content,
			Tags:               videoDetails.Tags,
			Categories:         videoDetails.Categories,
			IsAllowComment:     videoDetails.IsAllowComment,
			Type:               videoDetails.Type,
			Status:             videoDetails.Status,
			CreatedAt:          videoDetails.CreatedAt,
			UpdatedAt:          videoDetails.UpdatedAt,
			NotificationStatus: model.NotificationSendStatusSent,
			Media:              videoDetails.Media,
			Thumbnail:          videoDetails.Thumbnail,
			ScheduledAt:        videoDetails.ScheduledAt,
			Platforms:          videoDetails.Platforms,
			PeerTubeVideoUUID:  videoDetails.PeerTubeVideoUUID,
		},
		Liked:               isLike,
		TotalUnreadComments: totalUnreadComments,
		OldestUnreadComment: &oldestUnreadCommentID,
	}

	if videoDetails.OwnerID != "" {
		var owner *vo.UserDto
		var err error
		if videoDetails.IsInternalOwner != nil && *videoDetails.IsInternalOwner {
			internalOwner, err := r.userRepo.FindByID(ctx, videoDetails.OwnerID)
			if err == nil {
				owner = &vo.UserDto{
					ID:        uuid.MustParse(internalOwner.ID),
					Email:     internalOwner.Email,
					FirstName: internalOwner.FirstName,
					LastName:  internalOwner.LastName,
					CreatedAt: internalOwner.CreatedAt,
					UpdatedAt: internalOwner.UpdatedAt,
					Avatar:    internalOwner.Avatar,
				}
			}
		} else {
			if apiKey != "" {
				owner, err = user.UserService().GetUserByID(ctx, videoDetails.OwnerID, apiKey)
			}
		}
		if err != nil {
			slog.Warn("failed to fetch owner details", "owner_id", videoDetails.OwnerID, "error", err)
		}
		if owner != nil {
			reelResponse.OwnerID = owner.ID.String()
			reelResponse.Owner = &model.AuthorBaseInfoDto{
				ID:        owner.ID,
				Email:     owner.Email,
				FirstName: owner.FirstName,
				LastName:  owner.LastName,
				Avatar:    owner.Avatar,
			}
		}
	}

	_ = reels.ReelCacheService().CacheReelResponse(ctx, reelID, reelResponse)

	return reelResponse, nil
}

func (r *reelRepository) GetPublishedReelStatsFromDB(ctx context.Context, reelBaseInfo model.ReelBaseInfo, userID *string) (*model.ReelResponse, error) {
	cachedReelResponse := &model.ReelResponse{}
	if err := reels.ReelCacheService().GetCachedReelResponse(ctx, reelBaseInfo.ID, cachedReelResponse); err == nil {
		cachedReelResponse.ReelBaseInfo = reelBaseInfo
		return cachedReelResponse, nil
	}

	var (
		isLike                bool
		totalUnreadComments   int64
		oldestUnreadCommentID int64
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("recovered from panic in GetPublishedReelStatsFromDB - CountUnreadComments", "err", rec)
			}
		}()
		if userID != nil {
			var err error
			totalUnreadComments, oldestUnreadCommentID, err = r.CountUnreadComments(gCtx, reelBaseInfo.ID, userID)
			if err != nil {
				return fmt.Errorf("failed to count unread comments: %w", err)
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	reelResponse := &model.ReelResponse{
		ReelBaseInfo:        reelBaseInfo,
		Liked:               isLike,
		TotalUnreadComments: totalUnreadComments,
		OldestUnreadComment: &oldestUnreadCommentID,
	}

	_ = reels.ReelCacheService().CacheReelResponse(ctx, reelBaseInfo.ID, reelResponse)

	return reelResponse, nil
}

func (r *reelRepository) GetReelsResponseFromDB(ctx context.Context, reelIDs []string, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) ([]*model.ReelResponse, error) {
	if len(reelIDs) == 0 {
		return []*model.ReelResponse{}, nil
	}

	reelResponses := make([]*model.ReelResponse, len(reelIDs))
	g, gCtx := errgroup.WithContext(ctx)

	for i, id := range reelIDs {
		index, reelID := i, id
		g.Go(func() error {
			defer func() {
				if rec := recover(); rec != nil {
					slog.Error("recovered from panic in GetReelsResponseFromDB", "reel_id", reelID, "err", rec)
				}
			}()
			response, err := r.GetReelResponseFromDB(gCtx, reelID, userID, apiKey, userMapping)
			if err != nil {
				return fmt.Errorf("failed to get reel %s: %w", reelID, err)
			}
			reelResponses[index] = response
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return reelResponses, nil
}

func (reel *reelRepository) GetReelsFromDBWithCursor(ctx context.Context, params model.ReelCursorParams, userID *string, apiKey string, userMapping *model.PeerTubeUserMapping) (*model.ReelCursorResponse, error) {
	defaultLimit := 50
	if params.Limit == nil {
		params.Limit = &defaultLimit
	}
	limit := *params.Limit

	additionalFilters := bson.M{}

	if params.ApprovingStatus != "" {
		additionalFilters["approving_status"] = params.ApprovingStatus
	}

	if params.Status != "" {
		additionalFilters["status"] = params.Status
	}

	if params.Search != nil && *params.Search != "" {
		additionalFilters["$or"] = []bson.M{
			{"title": bson.M{"$regex": *params.Search, "$options": "i"}},
			{"description": bson.M{"$regex": *params.Search, "$options": "i"}},
			{"content": bson.M{"$regex": *params.Search, "$options": "i"}},
		}
	}

	if params.IsOwner != nil && *params.IsOwner == true {
		additionalFilters["owner_id"] = *params.IsOwner
	} else {
		//additionalFilters["$and"] = []bson.M{
		//	{"owner_id": bson.M{"ne": *params.IsOwner}},
		//	{"status": model.Published},
		//	{"approving_status": model.ReelApprovingStatusApproved},
		//}
	}

	if len(params.Tags) > 0 {
		additionalFilters["tags"] = bson.M{"$in": params.Tags}
	}

	if len(params.Platforms) > 0 {
		additionalFilters["platforms"] = bson.M{"$in": params.Platforms}
	}

	additionalFilters["is_hidden"] = bson.M{"$ne": true}

	type ReelCursorInfo struct {
		ID        string    `json:"id"`
		UpdatedAt time.Time `json:"updated_at"`
	}

	var (
		cursorInfo            *ReelCursorInfo
		totalCount            int64
		wg                    sync.WaitGroup
		err                   error
		listReels             []model.ReelBaseInfo
		reelIDs               []string
		reelsStats            []model.ReelBaseStats
		internalUserIDs       []string
		externalUserIDs       []string
		internalUsers         []dtos.UserBaseInfo
		externalUsers         *[]vo.UserDto
		mappedUserIsLikeReels map[string]bool
	)
	if params.Cursor != nil && *params.Cursor != "" {
		data, err := base64.URLEncoding.DecodeString(*params.Cursor)
		if err != nil {
			return nil, fmt.Errorf("failed to decode cursor: %w", err)
		}

		cursorInfo = &ReelCursorInfo{}
		if err := json.Unmarshal(data, cursorInfo); err != nil {
			return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
		}
	}

	filter := bson.M{}
	for k, v := range additionalFilters {
		filter[k] = v
	}

	if cursorInfo != nil {
		filter["$or"] = []bson.M{
			{"created_at": bson.M{"$lt": cursorInfo.UpdatedAt}},
			{
				"created_at": cursorInfo.UpdatedAt,
			},
		}
	}

	findOptions := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetLimit(int64(limit + 1))
	collection := reel.db.Collection(reelCollection)

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		totalCount, err = collection.CountDocuments(ctx, additionalFilters)
		return err
	})
	g.Go(func() error {
		cursor, err := collection.Find(ctx, filter, findOptions)
		if err != nil {
			return err
		}
		defer cursor.Close(ctx)
		err = cursor.All(ctx, &listReels)
		return err
	})
	if err = g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to find reels: %w", err)
	}

	hasNext := len(listReels) > limit
	if hasNext {
		listReels = listReels[:limit]
	}

	reelResponses := make([]*model.ReelResponse, len(listReels))
	wg.Add(len(listReels))
	for idx, reelInfo := range listReels {
		start := time.Now()
		go func(idx int, reelInfo model.ReelBaseInfo) {
			defer wg.Done()
			response, err := reel.GetPublishedReelStatsFromDB(ctx, reelInfo, userID)
			if err != nil {
				return
			}
			reelResponses[idx] = response
			reelIDs = append(reelIDs, response.ID)
			if reelInfo.IsInternalOwner != nil && *reelInfo.IsInternalOwner {
				internalUserIDs = append(internalUserIDs, reelInfo.OwnerID)
			} else {
				externalUserIDs = append(externalUserIDs, reelInfo.OwnerID)
			}
		}(idx, reelInfo)
		global.Logger.Info("GetPublishedReelStatsFromDB", zap.Any("time", time.Since(start)))
	}
	wg.Wait()

	g3, _ := errgroup.WithContext(ctx)
	g3.Go(func() error {
		reelsStats, err = reel.StatsReelsByIDs(ctx, reelIDs, &bson.M{})
		return err
	})
	g3.Go(func() error {
		if len(internalUserIDs) > 0 {
			internalUsers, _, err = reel.userRepo.ListUserByIDs(ctx, internalUserIDs)
			return err
		}
		return nil
	})
	g3.Go(func() error {
		if userID != nil {
			mappedUserIsLikeReels, err = reel.UserIsLikeVideos(ctx, reelIDs, *userID)
			return err
		}
		return nil
	})
	g3.Go(func() error {
		if len(externalUserIDs) > 0 && apiKey != "" {
			externalUsers, err = user.UserService().ListUserByIds(ctx, externalUserIDs, apiKey)
			return err
		}
		return nil
	})
	if err = g3.Wait(); err != nil {
		return nil, err
	}

	if len(reelResponses) > 0 {
		mappedReelsStats := make(map[string]model.ReelBaseStats)
		mappedInternalUsers := make(map[string]*model.AuthorBaseInfoDto)
		mappedExternalUsers := make(map[string]vo.UserDto)

		if len(reelsStats) > 0 {
			for _, reelStats := range reelsStats {
				mappedReelsStats[reelStats.ReelID] = reelStats
			}
		}
		if len(internalUsers) > 0 {
			for _, internalOwner := range internalUsers {
				mappedInternalUsers[internalOwner.ID] = &model.AuthorBaseInfoDto{
					ID:        uuid.MustParse(internalOwner.ID),
					Email:     internalOwner.Email,
					FirstName: internalOwner.FirstName,
					LastName:  internalOwner.LastName,
					Avatar:    internalOwner.Avatar,
				}
			}
		}
		if externalUsers != nil && len(*externalUsers) > 0 {
			for _, userInfo := range *externalUsers {
				mappedExternalUsers[*userInfo.ExternalID] = userInfo
			}
		}

		for _, reelInfo := range reelResponses {
			if _, ok := mappedReelsStats[reelInfo.ID]; ok {
				reelStats := mappedReelsStats[reelInfo.ID]
				reelInfo.Likes = reelStats.Likes
				reelInfo.TotalComments = reelStats.TotalComments
				reelInfo.Dislikes = reelStats.Dislikes
				reelInfo.Views = reelStats.Views
			}
			if _, ok := mappedUserIsLikeReels[reelInfo.ID]; ok {
				reelInfo.Liked = mappedUserIsLikeReels[reelInfo.ID]
			}
			if reelInfo.IsInternalOwner == nil || !*reelInfo.IsInternalOwner {
				if _, ok := mappedExternalUsers[reelInfo.OwnerID]; ok {
					owner := mappedExternalUsers[reelInfo.OwnerID]
					reelInfo.OwnerID = owner.ID.String()
					reelInfo.Owner = &model.AuthorBaseInfoDto{
						ID:        owner.ID,
						Email:     owner.Email,
						FirstName: owner.FirstName,
						LastName:  owner.LastName,
						Avatar:    owner.Avatar,
					}
				}
			} else {
				if _, ok := mappedInternalUsers[reelInfo.OwnerID]; ok {
					reelInfo.Owner = mappedInternalUsers[reelInfo.OwnerID]
				}
			}
		}
	}

	var nextCursor string
	if hasNext && len(listReels) > 0 {
		lastReel := listReels[len(listReels)-1]
		cursorInfo := ReelCursorInfo{
			ID:        lastReel.ID,
			UpdatedAt: lastReel.CreatedAt,
		}

		data, err := json.Marshal(cursorInfo)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal next cursor: %w", err)
		}
		nextCursor = base64.URLEncoding.EncodeToString(data)
	}

	return &model.ReelCursorResponse{
		Reels:         convertToReelResponses(reelResponses),
		Total:         int(totalCount),
		NumberOfItems: len(reelResponses),
		HasNext:       hasNext,
		NextCursor:    nextCursor,
	}, nil
}

func convertToReelResponses(responses []*model.ReelResponse) []model.ReelResponse {
	result := make([]model.ReelResponse, len(responses))
	for i, resp := range responses {
		result[i] = *resp
	}
	return result
}

func (r *reelRepository) UserIsLikeVideo(ctx context.Context, id string, userID string) (bool, error) {
	cachedIsLiked := map[string]interface{}{}
	if err := reels.ReelCacheService().GetCachedIsLiked(ctx, id, userID, &cachedIsLiked); err == nil {
		return cachedIsLiked["is_liked"].(bool), nil
	}

	pipeline := []bson.M{
		{
			"$match": bson.M{
				"who":            userID,
				"action":         bson.M{"$in": []string{string(model.LogActionLikeReel), string(model.LogActionUnlikeReel)}},
				"status":         model.LogStatusSuccess,
				"after.items.id": id,
			},
		},
		{
			"$sort": bson.M{"created_at": -1},
		},
		{
			"$limit": 1,
		},
		{
			"$project": bson.M{
				"action":   1,
				"is_liked": "$after.items.is_liked",
			},
		},
	}

	cursor, err := r.db.Collection("logs").Aggregate(ctx, pipeline)
	if err != nil {
		slog.Error("failed to query logs for user like status", "reel_id", id, "user_id", userID, "error", err)
		return false, nil
	}
	defer cursor.Close(ctx)

	var result struct {
		Action string `bson:"action"`
		Items  struct {
			IsLiked bool `bson:"is_liked"`
		} `bson:"items"`
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			slog.Error("failed to decode log result", "reel_id", id, "user_id", userID, "error", err)
			return false, nil
		}

		isLiked := result.Action == string(model.LogActionLikeReel)

		_ = reels.ReelCacheService().CachedIsLiked(ctx, id, isLiked, userID)
		return isLiked, nil
	}

	_ = reels.ReelCacheService().CachedIsLiked(ctx, id, false, userID)
	return false, nil
}

func (r *reelRepository) UserIsLikeVideos(ctx context.Context, ids []string, userID string) (map[string]bool, error) {
	result := make(map[string]bool)

	uncachedIds := []string{}
	for _, id := range ids {
		cachedIsLiked := map[string]interface{}{}
		if err := reels.ReelCacheService().GetCachedIsLiked(ctx, id, userID, &cachedIsLiked); err == nil {
			result[id] = cachedIsLiked["is_liked"].(bool)
		} else {
			uncachedIds = append(uncachedIds, id)
		}
	}

	if len(uncachedIds) == 0 {
		return result, nil
	}

	pipeline := []bson.M{
		{
			"$match": bson.M{
				"who":            userID,
				"action":         bson.M{"$in": []string{string(model.LogActionLikeReel), string(model.LogActionUnlikeReel)}},
				"status":         model.LogStatusSuccess,
				"after.items.id": bson.M{"$in": uncachedIds},
			},
		},
		{
			"$sort": bson.M{"created_at": -1},
		},
		{
			"$group": bson.M{
				"_id":    "$after.items.id",
				"action": bson.M{"$first": "$action"},
			},
		},
		{
			"$project": bson.M{
				"video_id": "$_id",
				"action":   1,
				"is_liked": bson.M{"$eq": []interface{}{"$action", string(model.LogActionLikeReel)}},
			},
		},
	}

	cursor, err := r.db.Collection("logs").Aggregate(ctx, pipeline)
	if err != nil {
		slog.Error("failed to query logs for user like status", "user_id", userID, "error", err)
		for _, id := range uncachedIds {
			result[id] = false
		}
		return result, nil
	}
	defer cursor.Close(ctx)

	var dbResult struct {
		VideoID string `bson:"video_id"`
		Action  string `bson:"action"`
		IsLiked bool   `bson:"is_liked"`
	}

	foundIds := make(map[string]bool)
	for cursor.Next(ctx) {
		if err := cursor.Decode(&dbResult); err != nil {
			slog.Error("failed to decode log result", "user_id", userID, "error", err)
			continue
		}
		result[dbResult.VideoID] = dbResult.IsLiked
		foundIds[dbResult.VideoID] = true
	}

	for _, id := range uncachedIds {
		if !foundIds[id] {
			result[id] = false
		}
		_ = reels.ReelCacheService().CachedIsLiked(ctx, id, result[id], userID)
	}

	return result, nil
}

func (r *reelRepository) DetailVideoFromPeerTubeByUUID(ctx context.Context, id string, userMapping *model.PeerTubeUserMapping) (*model.VideoDetailsResponse, error) {
	pc := httpclient.NewPeerTubeClient()
	var (
		tokenResp *model.PeerTubeTokenResponse
		err       error
	)

	if userMapping != nil {
		tokenResp, err = pc.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to get user token: %w", err)
		}
	} else {
		tokenResp, err = pc.GetAdminToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get server token: %w", err)
		}
	}
	return pc.GetVideoDetails(ctx, id, tokenResp.AccessToken)
}

func (r *reelRepository) CountWithFilter(ctx context.Context, filter bson.M) (int64, error) {
	count, err := r.db.Collection(reelCollection).CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count reels with filter: %w", err)
	}

	return count, nil
}

func (r *reelRepository) UpdateReelByID(ctx context.Context, reelID string, reelInfo model.ReelBaseInfo) error {
	if _, err := r.db.Collection(reelCollection).UpdateOne(ctx, bson.M{"_id": reelID}, bson.M{"$set": reelInfo}); err != nil {
		return fmt.Errorf("failed to update reel by ID: %w", err)
	}
	return nil
}

func (r *reelRepository) UpdateReelPlatformsByIDs(ctx context.Context, reelIDs []string, platforms []string) error {
	if len(reelIDs) == 0 {
		return nil
	}

	now := time.Now()
	if _, err := r.db.Collection(reelCollection).UpdateMany(
		ctx,
		bson.M{"_id": bson.M{"$in": reelIDs}},
		bson.M{
			"$set": bson.M{
				"platforms":  platforms,
				"updated_at": now,
			},
		},
	); err != nil {
		return fmt.Errorf("failed to update reel platforms by IDs: %w", err)
	}

	for _, reelID := range reelIDs {
		_ = r.redisService.Del(ctx, fmt.Sprintf("reels:%s:%s", reelID, "reel_response"))
	}

	return nil
}

func (r *reelRepository) NewApprovedReelRecord(ctx context.Context, args model.ApprovedReelsBaseInfo) (model.ApprovedReelsBaseInfo, error) {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		if _, err := r.db.Collection(reelCollection).UpdateOne(gCtx, bson.M{"_id": args.ID}, bson.M{"$set": bson.M{"approved_status": args.ApprovingStatus}}); err != nil {
			return fmt.Errorf("failed to update reel approved status: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return model.ApprovedReelsBaseInfo{}, err
	}

	return args, nil
}

func (r *reelRepository) FindOneByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseInfo, error) {
	reelBaseInfo := model.ReelBaseInfo{}
	query := bson.M{"_id": reelID}
	if filter != nil {
		query = bson.M{"$and": []bson.M{
			{"_id": reelID},
			*filter,
		}}
	}

	if err := r.db.Collection(reelCollection).FindOne(ctx, query).Decode(&reelBaseInfo); err != nil {
		return model.ReelBaseInfo{}, fmt.Errorf("failed to find reel by ID: %w", err)
	}

	return reelBaseInfo, nil
}

func (r *reelRepository) FindOnePendingByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseInfo, error) {
	reelBaseInfo := model.ReelBaseInfo{}
	query := bson.M{"_id": reelID}
	if filter != nil {
		query = bson.M{"$and": []bson.M{
			{"_id": reelID},
			*filter,
		}}
	}

	if err := r.db.Collection(pendingReelCollection).FindOne(ctx, query).Decode(&reelBaseInfo); err != nil {
		return model.ReelBaseInfo{}, fmt.Errorf("failed to find pending reel by ID: %w", err)
	}

	return reelBaseInfo, nil
}

func (reel *reelRepository) StatsReelByID(ctx context.Context, reelID string, filter *bson.M) (model.ReelBaseStats, error) {
	cacheKey := fmt.Sprintf("reel_stats:%s:%v", reelID, *filter)
	cachedData, err := reel.redisService.Get(ctx, cacheKey)
	if err == nil {
		var reelBaseInfo model.ReelBaseStats
		if err := json.Unmarshal([]byte(cachedData), &reelBaseInfo); err == nil {
			return reelBaseInfo, nil
		}
		global.Logger.Warn("Failed to deserialize cached reel stats", zap.String("reelID", reelID), zap.Error(err))
	}

	opts := options.FindOneAndUpdate()
	opts.SetReturnDocument(options.After)
	opts.SetUpsert(true)

	var updatedStats model.ReelBaseStats
	updateDoc := bson.M{"$set": updatedStats}
	res := reel.db.Collection(reelStatsCollection).FindOneAndUpdate(ctx, bson.M{"_id": reelID}, updateDoc, opts)
	if res.Err() != nil {
		return model.ReelBaseStats{}, res.Err()
	}

	if err := res.Decode(&updatedStats); err != nil {
		return model.ReelBaseStats{}, err
	}

	serializedData, marshalErr := json.Marshal(updatedStats)
	if marshalErr != nil {
		global.Logger.Error("Failed to serialize reel stats for caching", zap.String("reelID", reelID), zap.Error(marshalErr))
	} else {
		if cacheErr := reel.redisService.Set(ctx, cacheKey, string(serializedData), 0); cacheErr != nil {
			global.Logger.Error("Failed to cache reel stats", zap.String("reelID", reelID), zap.Error(cacheErr))
		}
	}

	return updatedStats, nil
}

func (reel *reelRepository) UpdateOneByID(ctx context.Context, reelArgs model.ReelBaseInfo) error {
	_, err := reel.db.Collection(reelCollection).UpdateOne(ctx, bson.M{"_id": reelArgs.ID}, bson.M{"$set": reelArgs})
	return err
}

func (reel *reelRepository) GetTotalComments(ctx context.Context, reelID string) (int64, error) {
	count, err := reel.db.Collection(commentCollection).CountDocuments(ctx, bson.M{"post_id": reelID})
	if err == nil {
		_ = reels.ReelCacheService().CacheTotalComments(ctx, reelID, count)
	}
	return count, nil
}

func (reel *reelRepository) FindManyWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error) {
	cursor, err := reel.db.Collection(reelCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var listReels []model.ReelBaseInfo
	if err := cursor.All(ctx, &listReels); err != nil {
		return nil, err
	}

	return listReels, nil
}

func (reel *reelRepository) DeleteReel(ctx context.Context, reelResponse model.ReelBaseInfo, userID string) error {
	var (
		wg       sync.WaitGroup
		postNoti *model.Notification
	)

	_ = reel.db.Collection(notificationsCollection).FindOne(ctx, bson.M{"post_id": reelResponse.ID}).Decode(&postNoti)
	reelResponse.Status = model.Deleted
	reelResponse.UpdatedAt = time.Now()
	reelResponse.UpdatedBy = &userID

	wg.Add(3)
	go func() {
		defer wg.Done()
		_, err := reel.db.Collection(postCollection).DeleteOne(ctx, bson.M{"_id": reelResponse.ID})
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		_, err := reel.db.Collection(deletedPostCollection).InsertOne(ctx, reelResponse)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		_, err := reel.db.Collection(notificationsCollection).UpdateOne(ctx, bson.M{"post_id": reelResponse.ID}, bson.M{"$set": bson.M{"status": model.NotificationSendStatusDeleted}})

		if err != nil {
			return
		}
	}()
	wg.Wait()

	return nil
}

func (reel *reelRepository) CreateReelSchedule(ctx context.Context, schedule model.ReelSchedule) (model.ReelSchedule, error) {
	scheduleOpts := options.FindOneAndUpdate()
	scheduleOpts.SetReturnDocument(options.After)
	scheduleOpts.SetUpsert(true)

	var updatedSchedule model.ReelSchedule
	scheduleUpdateDoc := bson.M{"$set": schedule}
	scheduleRes := reel.db.Collection(reelScheduleCollection).FindOneAndUpdate(ctx, bson.M{"reel_id": schedule.ReelID}, scheduleUpdateDoc, scheduleOpts)
	if scheduleRes.Err() != nil {
		return model.ReelSchedule{}, scheduleRes.Err()
	}

	if err := scheduleRes.Decode(&updatedSchedule); err != nil {
		return model.ReelSchedule{}, err
	}

	_, err := reel.db.Collection(pendingReelCollection).UpdateOne(
		ctx,
		bson.M{"_id": schedule.ReelID},
		bson.M{"$set": bson.M{"scheduled_at": schedule.ScheduledAt}},
	)
	if err != nil {
		global.Logger.Warn("Failed to update reel scheduled_at field",
			zap.String("reel_id", schedule.ReelID),
			zap.Error(err))
	}
	return updatedSchedule, nil
}

func (reel *reelRepository) UpdateReelSchedule(ctx context.Context, scheduleID bson.ObjectID, update bson.M) error {
	result, err := reel.db.Collection(reelScheduleCollection).UpdateOne(ctx, bson.M{"_id": scheduleID}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (reel *reelRepository) UpdateReelScheduleByReelID(ctx context.Context, reelID string, update bson.M) error {
	result, err := reel.db.Collection(reelScheduleCollection).UpdateOne(ctx, bson.M{"reel_id": reelID}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (reel *reelRepository) DeleteReelSchedule(ctx context.Context, scheduleID bson.ObjectID) error {
	result, err := reel.db.Collection(reelScheduleCollection).DeleteOne(ctx, bson.M{"_id": scheduleID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (reel *reelRepository) FindReelScheduleByID(ctx context.Context, scheduleID bson.ObjectID) (model.ReelSchedule, error) {
	var schedule model.ReelSchedule
	err := reel.db.Collection(reelScheduleCollection).FindOne(ctx, bson.M{"_id": scheduleID}).Decode(&schedule)
	return schedule, err
}

func (reel *reelRepository) FindReelScheduleByReelID(ctx context.Context, reelID string) (model.ReelSchedule, error) {
	var schedule model.ReelSchedule
	err := reel.db.Collection(reelScheduleCollection).FindOne(ctx, bson.M{"reel_id": reelID}).Decode(&schedule)
	return schedule, err
}

func (reel *reelRepository) FindReelSchedules(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelSchedule, error) {
	cursor, err := reel.db.Collection(reelScheduleCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var schedules []model.ReelSchedule
	if err := cursor.All(ctx, &schedules); err != nil {
		return nil, err
	}
	return schedules, nil
}

func (reel *reelRepository) CountReelSchedules(ctx context.Context, filter bson.M) (int64, error) {
	return reel.db.Collection(reelScheduleCollection).CountDocuments(ctx, filter)
}

func (reel *reelRepository) FindPendingReelsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error) {
	cursor, err := reel.db.Collection(pendingReelCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var listReels []model.ReelBaseInfo
	if err := cursor.All(ctx, &listReels); err != nil {
		return nil, err
	}

	return listReels, nil
}

func (reel *reelRepository) CountPendingReels(ctx context.Context, filter bson.M) (int64, error) {
	count, err := reel.db.Collection(pendingReelCollection).CountDocuments(ctx, filter)
	if err != nil {
		return 0, nil
	}

	return count, nil
}

func (reel *reelRepository) GetUniqueCrawlerIDsFromPendingReels(ctx context.Context) ([]string, error) {
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"crawler_id": bson.M{"$exists": true, "$ne": nil},
			},
		},
		{
			"$group": bson.M{
				"_id": "$crawler_id",
			},
		},
		{
			"$project": bson.M{
				"crawler_id": "$_id",
				"_id":        0,
			},
		},
	}

	cursor, err := reel.db.Collection(pendingReelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		CrawlerID string `bson:"crawler_id"`
	}

	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	crawlerIDs := make([]string, len(results))
	for i, result := range results {
		crawlerIDs[i] = result.CrawlerID
	}

	return crawlerIDs, nil
}

func (reel *reelRepository) FindReelsWithPagination(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error) {
	cursor, err := reel.db.Collection(reelCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var listReels []model.ReelBaseInfo
	if err := cursor.All(ctx, &listReels); err != nil {
		return nil, err
	}

	return listReels, nil
}

func (reel *reelRepository) CountReels(ctx context.Context, filter bson.M) (int64, error) {
	count, err := reel.db.Collection(reelCollection).CountDocuments(ctx, filter)
	if err != nil {
		return 0, nil
	}

	return count, nil
}

// Enhanced stats methods implementation
func (reel *reelRepository) GetTotalCommentsForAllReels(ctx context.Context) (int64, error) {
	pipeline := []bson.M{
		{"$group": bson.M{"_id": nil, "total": bson.M{"$sum": "$total_comments"}}},
	}

	cursor, err := reel.db.Collection(reelStatsCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Total int64 `bson:"total"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.Total, nil
}

func (reel *reelRepository) CountScheduledReels(ctx context.Context, status string, startDate, endDate time.Time, userID string) (int64, error) {
	filter := bson.M{
		"created_at": bson.M{"$gte": startDate, "$lte": endDate},
	}

	if status != "" {
		filter["status"] = status
	}

	if userID != "" {
		filter["created_by"] = userID
	}

	return reel.db.Collection(reelScheduleCollection).CountDocuments(ctx, filter)
}

func (reel *reelRepository) CountReelsByTypeAndStatus(ctx context.Context, reelType string, status string, startDate, endDate time.Time, filter bson.M) (int64, error) {
	if reelType != "" {
		filter["type"] = reelType
	}
	if status != "" {
		filter["status"] = status
	}

	return reel.db.Collection(reelCollection).CountDocuments(ctx, filter)
}

func (reel *reelRepository) CountReelsByStatus(ctx context.Context, status string, startDate, endDate time.Time, userID string, filter bson.M) (int64, error) {
	if status != "" {
		switch status {
		case string(model.ReelApprovingStatusPending):
			filter["approving_status"] = model.ReelApprovingStatusPending
			filter["owner_id"] = userID
			return reel.db.Collection(pendingReelCollection).CountDocuments(ctx, filter)
		case string(model.Rejected):
			filter["approving_status"] = model.Rejected
			filter["owner_id"] = userID
			return reel.db.Collection(pendingReelCollection).CountDocuments(ctx, filter)
		case string(model.ReelApprovingStatusApproved):
			filter["approving_status"] = model.ReelApprovingStatusApproved
			filter["status"] = model.Private
			filter["owner_id"] = userID
			return reel.db.Collection(pendingReelCollection).CountDocuments(ctx, filter)
		default:
			break
		}
	}

	filter["owner_id"] = userID
	return reels.ReelInfoService().CountReelsByApprovingStatus(ctx, model.ReelApprovingStatus(status), filter)
}

func (reel *reelRepository) GetMostUsedTags(ctx context.Context, limit int, startDate, endDate time.Time) ([]model.TagStats, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate, "$lte": endDate}}},
		{"$unwind": "$tags"},
		{"$group": bson.M{
			"_id":   "$tags",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": int64(limit)},
		{"$project": bson.M{
			"tag":   "$_id",
			"count": "$count",
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tagStats []model.TagStats
	for cursor.Next(ctx) {
		var result struct {
			Tag   string `bson:"tag"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		tagStats = append(tagStats, model.TagStats{
			Tag:        result.Tag,
			Count:      result.Count,
			GrowthRate: 0, // Calculate growth rate if needed
		})
	}

	return tagStats, nil
}

func (reel *reelRepository) GetAverageVideoDuration(ctx context.Context, startDate, endDate time.Time) (float64, error) {
	pipeline := []bson.M{
		{"$match": bson.M{
			"created_at": bson.M{"$gte": startDate, "$lte": endDate},
			"type":       model.PostReelType,
		}},
		{"$unwind": "$media"},
		{"$match": bson.M{"media.type": "video"}},
		{"$group": bson.M{
			"_id":         nil,
			"avgDuration": bson.M{"$avg": "$media.duration"},
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		AvgDuration *float64 `bson:"avgDuration"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	if result.AvgDuration == nil {
		return 0, nil
	}

	return *result.AvgDuration, nil
}

func (reel *reelRepository) CountReelsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	filter := bson.M{
		"created_at": bson.M{"$gte": startDate, "$lte": endDate},
	}

	return reel.db.Collection(reelCollection).CountDocuments(ctx, filter)
}

func (reel *reelRepository) GetActiveUsersCount(ctx context.Context, period string) (int64, error) {
	var startDate time.Time
	now := time.Now()

	switch period {
	case "day":
		startDate = now.Truncate(24 * time.Hour)
	case "week":
		startDate = now.AddDate(0, 0, -7)
	case "month":
		startDate = now.AddDate(0, -1, 0)
	default:
		startDate = now.AddDate(0, 0, -7)
	}

	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate}}},
		{"$group": bson.M{"_id": "$owner_id"}},
		{"$count": "active_users"},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		ActiveUsers int64 `bson:"active_users"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.ActiveUsers, nil
}

func (reel *reelRepository) GetNewUsersCount(ctx context.Context, period string) (int64, error) {
	// This would typically query a users collection
	// For now, return a placeholder implementation
	return 0, nil
}

func (reel *reelRepository) GetAverageWatchTime(ctx context.Context) (float64, error) {
	// This would typically come from analytics data
	// For now, return a placeholder value
	return 120.0, nil // 2 minutes average
}

func (reel *reelRepository) GetTotalViewsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate, "$lte": endDate}}},
		{"$group": bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$views"},
		}},
	}

	cursor, err := reel.db.Collection(reelStatsCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Total int64 `bson:"total"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.Total, nil
}

func (reel *reelRepository) GetTotalLikesByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"action": bson.M{"$in": []string{"like_reel", "unlike_reel"}},
				"created_at": bson.M{
					"$gte": startDate,
					"$lte": endDate,
				},
			},
		},
		{
			"$group": bson.M{
				"_id": bson.M{
					"who":     "$who",
					"reel_id": "$after.reel_id",
				},
				"latest_action": bson.M{"$last": "$action"},
				"created_at":    bson.M{"$last": "$created_at"},
			},
		},
		{
			"$match": bson.M{
				"latest_action": "like_reel",
			},
		},
		{
			"$group": bson.M{
				"_id":   nil,
				"total": bson.M{"$sum": 1},
			},
		},
	}

	cursor, err := reel.db.Collection("logs").Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Total int64 `bson:"total"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.Total, nil
}

func (reel *reelRepository) GetTotalCommentsByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"action": bson.M{"$in": []string{"create_comment", "delete_comment"}},
				"created_at": bson.M{
					"$gte": startDate,
					"$lte": endDate,
				},
			},
		},
		{
			"$group": bson.M{
				"_id": bson.M{
					"who":        "$who",
					"reel_id":    "$after.reel_id",
					"comment_id": "$after.comment_id",
				},
				"latest_action": bson.M{"$last": "$action"},
				"created_at":    bson.M{"$last": "$created_at"},
			},
		},
		{
			"$match": bson.M{
				"latest_action": "create_comment",
			},
		},
		{
			"$group": bson.M{
				"_id":   nil,
				"total": bson.M{"$sum": 1},
			},
		},
	}

	cursor, err := reel.db.Collection("logs").Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Total int64 `bson:"total"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.Total, nil
}

func (reel *reelRepository) GetTotalSharesByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	return 0, nil
}

func (reel *reelRepository) GetActiveUsersCountByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate, "$lte": endDate}}},
		{"$group": bson.M{"_id": "$owner_id"}},
		{"$count": "active_users"},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		ActiveUsers int64 `bson:"active_users"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}

	return result.ActiveUsers, nil
}

func (reel *reelRepository) GetRecentReelsWithEngagement(ctx context.Context, startDate time.Time, limit int) ([]model.ReelEngagementData, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate}}},
		{"$sort": bson.M{"created_at": -1}},
		{"$limit": int64(limit)},
		{"$lookup": bson.M{
			"from":         reelStatsCollection,
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "stats",
		}},
		{"$unwind": "$stats"},
		{"$project": bson.M{
			"id":         "$_id",
			"title":      "$title",
			"views":      "$stats.views",
			"likes":      "$stats.likes",
			"comments":   "$stats.total_comments",
			"shares":     bson.M{"$ifNull": []interface{}{"$stats.shares", 0}},
			"created_at": "$created_at",
			"owner_id":   "$owner_id",
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var reels []model.ReelEngagementData
	for cursor.Next(ctx) {
		var reel model.ReelEngagementData
		if err := cursor.Decode(&reel); err != nil {
			continue
		}
		reels = append(reels, reel)
	}

	return reels, nil
}

func (reel *reelRepository) GetReelViewsByDateRange(ctx context.Context, reelID string, startDate, endDate time.Time) (int64, error) {
	filter := bson.M{"_id": reelID}
	var stats model.ReelBaseStats
	err := reel.db.Collection(reelStatsCollection).FindOne(ctx, filter).Decode(&stats)
	if err != nil {
		return 0, nil
	}
	return int64(stats.Views), nil
}

func (reel *reelRepository) GetTrendingTags(ctx context.Context, startDate time.Time, limit int) ([]model.TagData, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate}}},
		{"$unwind": "$tags"},
		{"$group": bson.M{
			"_id":   "$tags",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": int64(limit)},
		{"$project": bson.M{
			"tag":        "$_id",
			"count":      "$count",
			"growthRate": 0, // Calculate growth rate if needed
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tags []model.TagData
	for cursor.Next(ctx) {
		var tag model.TagData
		if err := cursor.Decode(&tag); err != nil {
			continue
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

func (reel *reelRepository) GetTopContributors(ctx context.Context, startDate time.Time, limit int) ([]model.ContributorData, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate}}},
		{"$group": bson.M{
			"_id":            "$owner_id",
			"reels_count":    bson.M{"$sum": 1},
			"total_views":    bson.M{"$sum": "$views"},
			"total_likes":    bson.M{"$sum": "$likes"},
			"total_comments": bson.M{"$sum": "$total_comments"},
		}},
		{"$sort": bson.M{"total_views": -1}},
		{"$limit": int64(limit)},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "user",
		}},
		{"$unwind": "$user"},
		{"$project": bson.M{
			"user_id":        "$_id",
			"username":       "$user.username",
			"reels_count":    "$reels_count",
			"total_views":    "$total_views",
			"total_likes":    "$total_likes",
			"total_comments": "$total_comments",
			"engagement":     bson.M{"$multiply": []interface{}{bson.M{"$divide": []interface{}{"$total_likes", "$total_views"}}, 100}},
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var contributors []model.ContributorData
	for cursor.Next(ctx) {
		var contributor model.ContributorData
		if err := cursor.Decode(&contributor); err != nil {
			continue
		}
		contributors = append(contributors, contributor)
	}

	return contributors, nil
}

func (reel *reelRepository) GetTopReelsByMetric(ctx context.Context, metric string, startDate time.Time, limit int) ([]model.ReelMetricData, error) {
	sortField := metric
	switch metric {
	case "views", "likes", "comments", "shares":
		// These are valid metrics
	default:
		sortField = "views"
	}

	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": startDate}}},
		{"$lookup": bson.M{
			"from":         reelStatsCollection,
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "stats",
		}},
		{"$unwind": "$stats"},
		{"$sort": bson.M{fmt.Sprintf("stats.%s", sortField): -1}},
		{"$limit": int64(limit)},
		{"$project": bson.M{
			"id":         "$_id",
			"title":      "$title",
			"views":      "$stats.views",
			"likes":      "$stats.likes",
			"comments":   "$stats.total_comments",
			"shares":     bson.M{"$ifNull": []interface{}{"$stats.shares", 0}},
			"owner_id":   "$owner_id",
			"created_at": "$created_at",
		}},
	}

	cursor, err := reel.db.Collection(reelCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var reels []model.ReelMetricData
	for cursor.Next(ctx) {
		var reel model.ReelMetricData
		if err := cursor.Decode(&reel); err != nil {
			continue
		}
		reels = append(reels, reel)
	}

	return reels, nil
}
