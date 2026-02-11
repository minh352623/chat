package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/mapper"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/crawler"
	"ecom/internal/service/peertube"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"
	"ecom/internal/utils"
	"ecom/pkg/pagination"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type reelInfoServiceImpl struct {
	reelRepo        repo.IReelRepository
	userRepo        repo.IUserRepository
	videoReportRepo repo.IVideoReportRepository
	peerTubeService peertube.IPeerTubeService
	reelsMapper     mapper.IReelsMapper
}

func NewReelInfoServiceImpl(
	reelRepo repo.IReelRepository,
	userRepo repo.IUserRepository,
	videoReportRepo repo.IVideoReportRepository,
	peerTubeService peertube.IPeerTubeService,
	reelsMapper mapper.IReelsMapper,
) reels.IReelInfoService {
	return &reelInfoServiceImpl{
		reelRepo:        reelRepo,
		userRepo:        userRepo,
		videoReportRepo: videoReportRepo,
		peerTubeService: peerTubeService,
		reelsMapper:     reelsMapper,
	}
}

func NewReelDashboardInfoServiceImpl(
	reelRepo repo.IReelRepository,
	userRepo repo.IUserRepository,
	videoReportRepo repo.IVideoReportRepository,
	peerTubeService peertube.IPeerTubeService,
	reelsMapper mapper.IReelsMapper,
) reels.IReelDashboardInfoService {
	return &reelInfoServiceImpl{
		reelRepo:        reelRepo,
		userRepo:        userRepo,
		videoReportRepo: videoReportRepo,
		peerTubeService: peerTubeService,
		reelsMapper:     reelsMapper,
	}
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForDashboard(ctx context.Context, userID string, cursorParams model.ReelPaginationParams) (*model.ReelPaginationResponse, error) {
	if cursorParams.PageSize == nil {
		pageSize := 10
		cursorParams.PageSize = &pageSize
	}

	if cursorParams.Page == nil {
		page := 1
		cursorParams.Page = &page
	}

	reelsResponse := &model.ReelPaginationResponse{
		Reels:    make([]model.ReelResponse, 0),
		Page:     *cursorParams.Page,
		PageSize: *cursorParams.PageSize,
	}

	offset := (*cursorParams.Page - 1) * *cursorParams.PageSize

	filter := bson.M{}

	if cursorParams.Search != nil && *cursorParams.Search != "" {
		filter["$or"] = []bson.M{
			{"title": bson.M{"$regex": *cursorParams.Search, "$options": "i"}},
			{"description": bson.M{"$regex": *cursorParams.Search, "$options": "i"}},
			{"content": bson.M{"$regex": *cursorParams.Search, "$options": "i"}},
		}
	}

	if len(cursorParams.Keywords) > 0 {
		var keywordFilters []bson.M
		for _, keyword := range cursorParams.Keywords {
			keyword = strings.TrimSpace(keyword)
			if keyword != "" {
				keywordFilters = append(keywordFilters, bson.M{
					"$or": []bson.M{
						{"title": bson.M{"$regex": keyword, "$options": "i"}},
						{"description": bson.M{"$regex": keyword, "$options": "i"}},
						{"content": bson.M{"$regex": keyword, "$options": "i"}},
					},
				})
			}
		}

		if len(keywordFilters) > 0 {
			if _, exists := filter["$or"]; exists {
				filter["$and"] = []bson.M{
					{"$or": filter["$or"]},
					{"$or": keywordFilters},
				}
				delete(filter, "$or")
			} else {
				filter["$or"] = keywordFilters
			}
		}
	}

	if len(cursorParams.Tags) > 0 {
		var lowerCaseTags []string
		for _, tagInfo := range cursorParams.Tags {
			tagInfo = strings.ToLower(strings.TrimSpace(tagInfo))
			if tagInfo != "" {
				lowerCaseTags = append(lowerCaseTags, fmt.Sprintf("#%s", tagInfo))
				lowerCaseTags = append(lowerCaseTags, fmt.Sprintf("%s", tagInfo))
			}
		}
		if len(lowerCaseTags) > 0 {
			filter["tags"] = bson.M{"$in": lowerCaseTags}
		}
	}

	if len(cursorParams.Playlist) > 0 {
		filter["playlist"] = bson.M{"$in": cursorParams.Playlist}
	}

	if len(cursorParams.IgnoreID) > 0 {
		filter["_id"] = bson.M{"$nin": cursorParams.IgnoreID}
	}

	if len(cursorParams.Categories) > 0 {
		var lowerCaseCategories []string
		for _, categoryInfo := range cursorParams.Categories {
			categoryInfo = strings.ToLower(strings.TrimSpace(categoryInfo))
			if categoryInfo != "" {
				lowerCaseCategories = append(lowerCaseCategories, fmt.Sprintf("%s", categoryInfo))
			}
		}
		if len(lowerCaseCategories) > 0 {
			filter["categories"] = bson.M{"$in": lowerCaseCategories}
		}
	}

	if len(cursorParams.Platforms) > 0 {
		var lowerCasePlatforms []string
		for _, platformInfo := range cursorParams.Platforms {
			platformInfo = strings.ToLower(strings.TrimSpace(platformInfo))
			if platformInfo != "" {
				lowerCasePlatforms = append(lowerCasePlatforms, fmt.Sprintf("%s", platformInfo))
			}
		}
		if len(lowerCasePlatforms) > 0 {
			filter["platforms"] = bson.M{"$in": lowerCasePlatforms}
		}
	}

	if cursorParams.Status != "" {
		filter["status"] = cursorParams.Status
	}

	if cursorParams.ApprovingStatus != "" {
		if cursorParams.ApprovingStatus != model.ReelApprovingStatusScheduled {
			filter["approving_status"] = cursorParams.ApprovingStatus
			filter["owner_id"] = userID
		} else {
			filter["created_by"] = userID
			filter["$or"] = []bson.M{
				{"status": model.ReelScheduleStatusPendingImport},
				{"status": model.ReelScheduleStatusPending},
			}
		}
	} else {
		filter["owner_id"] = userID
	}

	opts := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(*cursorParams.PageSize))

	sortField := "created_at"
	sortOrder := -1

	if cursorParams.Sort != nil && *cursorParams.Sort != "" {
		sortField = *cursorParams.Sort
	}

	if cursorParams.Sorted != nil {
		if *cursorParams.Sorted == model.ReelSortedASC {
			sortOrder = 1
		} else {
			sortOrder = -1
		}
	}

	opts.SetSort(bson.M{sortField: sortOrder})

	var (
		err    error
		reels  []model.ReelBaseInfo
		apiKey string
	)

	g, _ := errgroup.WithContext(ctx)

	g.Go(func() error {
		total, err := reel.CountReelsByApprovingStatus(ctx, cursorParams.ApprovingStatus, filter)
		if err != nil {
			return fmt.Errorf("failed to count reels: %w", err)
		}
		reelsResponse.Total = int(total)
		return nil
	})
	g.Go(func() error {
		reels, err = reel.findReelsByApprovingStatus(ctx, cursorParams.ApprovingStatus, filter, opts)
		return err
	})

	if err = g.Wait(); err != nil {
		return nil, err
	}

	listReels := make([]model.ReelResponse, len(reels))
	validReels := make([]model.ReelResponse, len(reels))

	var (
		reelIDs         []string
		reelsStats      []model.ReelBaseStats
		internalUserIDs []string
		externalUserIDs []string
		internalUsers   []dtos.UserBaseInfo
	)

	g2, _ := errgroup.WithContext(ctx)
	g2.SetLimit(len(reels))

	for i, reelBaseInfo := range reels {
		g2.Go(func() error {
			idx, reelInfo := i, reelBaseInfo
			switch cursorParams.ApprovingStatus {
			case model.ReelApprovingStatusPending, model.ReelApprovingStatusRejected, model.ReelApprovingStatusApproved:
				listReels[idx].ReelBaseInfo = reelInfo
				break
			case model.ReelApprovingStatusScheduled:
				listReels[idx].ReelBaseInfo = reelInfo
				listReels[idx].ApprovingStatus = model.ReelApprovingStatusScheduled
				break
			default:
				reelResponse, err := reel.reelRepo.GetReelStatsFromDB(ctx, reelInfo, &userID, apiKey, nil)
				if err != nil {
					return err
				}
				listReels[idx] = *reelResponse
				break
			}

			if listReels[idx].ID != "" {
				if listReels[idx].Status == model.Published && listReels[idx].ApprovingStatus == model.ReelApprovingStatusApproved {
					listReels[idx].ApprovingStatus = model.ReelApprovingStatusPublished
				}
				if listReels[idx].ScheduledAt != nil {
					listReels[idx].ApprovingStatus = model.ReelApprovingStatusScheduled
					if listReels[idx].Status == model.Published {
						listReels[idx].ApprovingStatus = model.ReelApprovingStatusPublished
					}
				}
				validReels[idx] = listReels[idx]
			}

			return nil
		})
	}
	if err = g2.Wait(); err != nil {
		return nil, err
	}

	for _, reelInfo := range validReels {
		if reelInfo.ApprovingStatus == model.ReelApprovingStatusPublished {
			reelIDs = append(reelIDs, reelInfo.ID)
		}
		if reelInfo.IsInternalOwner != nil && *reelInfo.IsInternalOwner {
			internalUserIDs = append(internalUserIDs, reelInfo.OwnerID)
		} else {
			externalUserIDs = append(externalUserIDs, reelInfo.OwnerID)
		}
	}

	g3, _ := errgroup.WithContext(ctx)
	g3.Go(func() error {
		reelsStats, err = reel.reelRepo.StatsReelsByIDs(ctx, reelIDs, &bson.M{})
		return err
	})
	g3.Go(func() error {
		internalUsers, _, err = reel.userRepo.ListUserByIDs(ctx, internalUserIDs)
		return err
	})
	if err = g3.Wait(); err != nil {
		return nil, err
	}

	if len(reelsStats) > 0 {
		mappedReelsStats := make(map[string]model.ReelBaseStats)
		for _, reelStats := range reelsStats {
			mappedReelsStats[reelStats.ReelID] = reelStats
		}
		for idx, reelInfo := range validReels {
			if _, ok := mappedReelsStats[reelInfo.ID]; ok {
				reelStats := mappedReelsStats[reelInfo.ID]

				validReels[idx].Likes = reelStats.Likes
				validReels[idx].TotalComments = reelStats.TotalComments
				validReels[idx].Dislikes = reelStats.Dislikes
				validReels[idx].Views = reelStats.Views
			}
		}
	}

	if len(internalUsers) > 0 {
		mappedInternalUsers := make(map[string]*model.AuthorBaseInfoDto)
		for _, internalOwner := range internalUsers {
			mappedInternalUsers[internalOwner.ID] = &model.AuthorBaseInfoDto{
				ID:        uuid.MustParse(internalOwner.ID),
				Email:     internalOwner.Email,
				FirstName: internalOwner.FirstName,
				LastName:  internalOwner.LastName,
				Avatar:    internalOwner.Avatar,
			}
		}
		for idx, reelInfo := range validReels {
			if _, ok := mappedInternalUsers[reelInfo.OwnerID]; ok {
				validReels[idx].Owner = mappedInternalUsers[reelInfo.OwnerID]
			}
		}
	}

	reelsResponse.Reels = validReels
	reelsResponse.TotalPage = (reelsResponse.Total + *cursorParams.PageSize - 1) / *cursorParams.PageSize

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) StatsOverview(ctx context.Context) (*model.StatsVideos, error) {
	var (
		totalLikes    int64
		totalReels    int64
		totalViews    int64
		totalShares   int64
		totalComments int64
		err           error
	)

	g, _ := errgroup.WithContext(ctx)

	g.Go(func() error {
		return reels.ReelCacheService().GetTotalLikes(ctx, &totalLikes)
	})
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalReels(ctx, &totalReels)
	})
	g.Go(func() error {
		serverStats, err := httpclient.NewPeerTubeClient().GetServerStats(ctx)
		if err != nil {
			global.Logger.Warn("failed to get server stats", zap.Error(err))
			return err
		}
		if serverStats != nil {
			totalViews = serverStats.TotalViews
			totalComments = serverStats.TotalComments
		}
		return nil
	})

	if err = g.Wait(); err != nil {
		return nil, err
	}

	return &model.StatsVideos{
		TotalLikes:    totalLikes,
		TotalVideos:   totalReels,
		TotalViews:    totalViews,
		TotalShares:   totalShares,
		TotalComments: totalComments,
	}, nil
}

func (reel *reelInfoServiceImpl) GetContentMetrics(ctx context.Context, period string, userID string) (*model.ContentMetrics, error) {
	var (
		totalVideos          int64
		totalArticles        int64
		totalScheduled       int64
		totalDraft           int64
		totalPublished       int64
		totalRejected        int64
		totalPending         int64
		totalApproved        int64
		totalReportsPending  int64
		totalReportsResolved int64
		totalReportsRejected int64
		totalReportsReview   int64
		wg                   sync.WaitGroup
	)

	startDate, endDate := utils.GetDateRangeForPeriod(period)

	wg.Add(12)
	go func() {
		defer wg.Done()
		totalVideos, _ = reel.reelRepo.CountReelsByTypeAndStatus(ctx, string(model.PostReelType), "", startDate, endDate, bson.M{})
	}()

	go func() {
		defer wg.Done()
		totalArticles, _ = reel.reelRepo.CountReelsByTypeAndStatus(ctx, string(model.PostArticleType), "", startDate, endDate, bson.M{})
	}()

	go func() {
		defer wg.Done()
		totalScheduled, _ = reel.reelRepo.CountScheduledReels(ctx, string(model.ReelScheduleStatusPending), startDate, endDate, userID)
	}()

	go func() {
		defer wg.Done()
		intTotalDraft, _ := crawler.CrawlerService().CountVideos(ctx, model.CrawlerVideoParams{})
		totalDraft = int64(intTotalDraft)
	}()

	go func() {
		defer wg.Done()
		totalPublished, _ = reel.reelRepo.CountReelsByStatus(ctx, string(model.Published), startDate, endDate, userID, bson.M{"status": model.Published})
	}()

	go func() {
		defer wg.Done()
		totalRejected, _ = reel.reelRepo.CountReelsByStatus(ctx, string(model.Rejected), startDate, endDate, userID, bson.M{})
	}()

	go func() {
		defer wg.Done()
		totalPending, _ = reel.reelRepo.CountReelsByStatus(ctx, string(model.Pending), startDate, endDate, userID, bson.M{})
	}()

	go func() {
		defer wg.Done()
		totalApproved, _ = reel.reelRepo.CountReelsByStatus(ctx, string(model.ReelApprovingStatusApproved), startDate, endDate, userID, bson.M{"scheduled_at": nil})
	}()

	go func() {
		defer wg.Done()
		totalReportsPending, _ = reel.videoReportRepo.CountVideoReportsByStatus(ctx, model.ReportStatusPending, &startDate, &endDate)
	}()

	go func() {
		defer wg.Done()
		totalReportsReview, _ = reel.videoReportRepo.CountVideoReportsByStatus(ctx, model.ReportStatusReviewed, &startDate, &endDate)
	}()

	go func() {
		defer wg.Done()
		totalReportsResolved, _ = reel.videoReportRepo.CountVideoReportsByStatus(ctx, model.ReportStatusResolved, &startDate, &endDate)
	}()

	go func() {
		defer wg.Done()
		totalReportsRejected, _ = reel.videoReportRepo.CountVideoReportsByStatus(ctx, model.ReportStatusRejected, &startDate, &endDate)
	}()

	wg.Wait()

	// Get most used tags
	mostUsedTags, _ := reel.reelRepo.GetMostUsedTags(ctx, 10, startDate, endDate)

	// Calculate average video duration
	avgDuration, _ := reel.reelRepo.GetAverageVideoDuration(ctx, startDate, endDate)

	return &model.ContentMetrics{
		TotalVideos:          totalVideos,
		TotalArticles:        totalArticles,
		TotalScheduled:       totalScheduled,
		TotalDraft:           totalDraft,
		TotalPublished:       totalPublished,
		TotalRejected:        totalRejected,
		TotalPending:         totalPending,
		TotalApproved:        totalApproved,
		TotalReportsPending:  totalReportsPending + totalReportsReview,
		TotalReportsResolved: totalReportsResolved,
		TotalReportsRejected: totalReportsRejected,
		AverageVideoDuration: avgDuration,
		MostUsedTags:         mostUsedTags,
	}, nil
}

func (reel *reelInfoServiceImpl) GetGrowthMetrics(ctx context.Context, period string) (*model.GrowthMetrics, error) {
	var (
		newReelsToday      int64
		newReelsThisWeek   int64
		newReelsThisMonth  int64
		viewsGrowthRate    float64
		likesGrowthRate    float64
		commentsGrowthRate float64
		usersGrowthRate    float64
		weeklyGrowth       []model.GrowthDataPoint
		monthlyGrowth      []model.GrowthDataPoint
	)

	today := time.Now()
	weekStart := today.AddDate(0, 0, -7)
	monthStart := today.AddDate(0, -1, 0)

	g, _ := errgroup.WithContext(ctx)
	g.SetLimit(7)

	g.Go(func() error {
		newReelsToday, _ = reel.reelRepo.CountReelsByDateRange(ctx, today, today.Add(24*time.Hour))
		return nil
	})
	g.Go(func() error {
		newReelsThisWeek, _ = reel.reelRepo.CountReelsByDateRange(ctx, weekStart, today)
		return nil
	})
	g.Go(func() error {
		newReelsThisMonth, _ = reel.reelRepo.CountReelsByDateRange(ctx, monthStart, today)
		return nil
	})
	g.Go(func() error {
		viewsGrowthRate, _ = reel.calculateGrowthRate(ctx, "views", period)
		return nil
	})
	g.Go(func() error {
		likesGrowthRate, _ = reel.calculateGrowthRate(ctx, "likes", period)
		return nil
	})
	g.Go(func() error {
		commentsGrowthRate, _ = reel.calculateGrowthRate(ctx, "comments", period)
		return nil
	})
	g.Go(func() error {
		usersGrowthRate, _ = reel.calculateGrowthRate(ctx, "users", period)
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	// Get weekly and monthly growth data
	weeklyGrowth, _ = reel.getGrowthDataPoints(ctx, "week", 12)
	monthlyGrowth, _ = reel.getGrowthDataPoints(ctx, "month", 12)

	return &model.GrowthMetrics{
		NewReelsToday:      newReelsToday,
		NewReelsThisWeek:   newReelsThisWeek,
		NewReelsThisMonth:  newReelsThisMonth,
		ViewsGrowthRate:    viewsGrowthRate,
		LikesGrowthRate:    likesGrowthRate,
		CommentsGrowthRate: commentsGrowthRate,
		UsersGrowthRate:    usersGrowthRate,
		WeeklyGrowth:       weeklyGrowth,
		MonthlyGrowth:      monthlyGrowth,
	}, nil
}

func (reel *reelInfoServiceImpl) GetUserActivityStats(ctx context.Context, period string) (*model.UserActivityStats, error) {
	var (
		dailyActiveUsers   int64
		weeklyActiveUsers  int64
		monthlyActiveUsers int64
		newUsersToday      int64
		newUsersThisWeek   int64
		newUsersThisMonth  int64
		topContributors    []model.UserStats
	)

	g, _ := errgroup.WithContext(ctx)
	g.SetLimit(7)

	g.Go(func() error {
		dailyActiveUsers, _ = reel.reelRepo.GetActiveUsersCount(ctx, "day")
		return nil
	})
	g.Go(func() error {
		weeklyActiveUsers, _ = reel.reelRepo.GetActiveUsersCount(ctx, "week")
		return nil
	})
	g.Go(func() error {
		monthlyActiveUsers, _ = reel.reelRepo.GetActiveUsersCount(ctx, "month")

		return nil
	})
	g.Go(func() error {
		newUsersToday, _ = reel.reelRepo.GetNewUsersCount(ctx, "day")

		return nil
	})
	g.Go(func() error {
		newUsersThisWeek, _ = reel.reelRepo.GetNewUsersCount(ctx, "week")

		return nil
	})
	g.Go(func() error {
		newUsersThisMonth, _ = reel.reelRepo.GetNewUsersCount(ctx, "month")

		return nil
	})
	g.Go(func() error {
		topContributors, _ = reel.getTopContributors(ctx, 10)
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &model.UserActivityStats{
		DailyActiveUsers:   dailyActiveUsers,
		WeeklyActiveUsers:  weeklyActiveUsers,
		MonthlyActiveUsers: monthlyActiveUsers,
		NewUsersToday:      newUsersToday,
		NewUsersThisWeek:   newUsersThisWeek,
		NewUsersThisMonth:  newUsersThisMonth,
		TopContributors:    topContributors,
	}, nil
}
func (reel *reelInfoServiceImpl) GetTimeSeriesData(ctx context.Context, period string) ([]model.TimeSeriesDataPoint, error) {
	var dataPoints []model.TimeSeriesDataPoint
	var startDate, endDate time.Time
	var interval string

	switch period {
	case "day":
		startDate = time.Now().AddDate(0, 0, -1)
		endDate = time.Now()
		interval = "hour"
	case "week":
		startDate = time.Now().AddDate(0, 0, -7)
		endDate = time.Now()
		interval = "day"
	case "month":
		startDate = time.Now().AddDate(0, -1, 0)
		endDate = time.Now()
		interval = "day"
	default:
		startDate = time.Now().AddDate(0, 0, -7)
		endDate = time.Now()
		interval = "day"
	}

	// Generate time series data points
	dataPoints = reel.generateTimeSeriesData(ctx, startDate, endDate, interval)

	return dataPoints, nil
}

// Helper methods for comprehensive stats
func (reel *reelInfoServiceImpl) calculateStatsOverview(ctx context.Context) model.StatsOverview {
	basicStats, err := reel.StatsOverview(ctx)
	if err != nil {
		global.Logger.Error("failed to get basic stats", zap.Error(err))
		return model.StatsOverview{
			LastUpdated: time.Now(),
		}
	}

	activeUsers, _ := reel.reelRepo.GetActiveUsersCount(ctx, "day")
	avgWatchTime, _ := reel.reelRepo.GetAverageWatchTime(ctx)
	engagementRate := utils.CalculateEngagementRate(basicStats.TotalLikes, basicStats.TotalViews, basicStats.TotalComments)

	return model.StatsOverview{
		TotalReels:       basicStats.TotalVideos,
		TotalViews:       basicStats.TotalViews,
		TotalLikes:       basicStats.TotalLikes,
		TotalComments:    basicStats.TotalComments,
		TotalShares:      basicStats.TotalShares,
		ActiveUsers:      activeUsers,
		AverageWatchTime: avgWatchTime,
		EngagementRate:   engagementRate,
		LastUpdated:      time.Now(),
	}
}

// Additional helper methods for comprehensive stats
func (reel *reelInfoServiceImpl) calculateGrowthRate(ctx context.Context, metric, period string) (float64, error) {
	startDate, endDate := utils.GetDateRangeForPeriod(period)

	// Get current period data
	currentValue, err := reel.getMetricValue(ctx, metric, startDate, endDate)
	if err != nil {
		return 0, err
	}

	// Get previous period data for comparison
	prevStartDate := startDate.Add(endDate.Sub(startDate) * -1)
	prevValue, err := reel.getMetricValue(ctx, metric, prevStartDate, startDate)
	if err != nil {
		return 0, err
	}

	return utils.CalculateGrowthRate(currentValue, prevValue), nil
}

func (reel *reelInfoServiceImpl) getMetricValue(ctx context.Context, metric string, startDate, endDate time.Time) (int64, error) {
	switch metric {
	case "views":
		return reel.reelRepo.GetTotalViewsByDateRange(ctx, startDate, endDate)
	case "likes":
		return reel.reelRepo.GetTotalLikesByDateRange(ctx, startDate, endDate)
	case "comments":
		return reel.reelRepo.GetTotalCommentsByDateRange(ctx, startDate, endDate)
	case "users":
		return reel.reelRepo.GetActiveUsersCountByDateRange(ctx, startDate, endDate)
	default:
		return 0, fmt.Errorf("unsupported metric: %s", metric)
	}
}

func (reel *reelInfoServiceImpl) getGrowthDataPoints(ctx context.Context, periodType string, limit int) ([]model.GrowthDataPoint, error) {
	var dataPoints []model.GrowthDataPoint
	var interval time.Duration

	switch periodType {
	case "week":
		interval = 7 * 24 * time.Hour
	case "month":
		interval = 30 * 24 * time.Hour
	default:
		interval = 7 * 24 * time.Hour
	}

	now := time.Now()
	for i := 0; i < limit; i++ {
		endDate := now.Add(time.Duration(-i) * interval)
		startDate := endDate.Add(-interval)

		reels, _ := reel.reelRepo.CountReelsByDateRange(ctx, startDate, endDate)
		views, _ := reel.reelRepo.GetTotalViewsByDateRange(ctx, startDate, endDate)
		likes, _ := reel.reelRepo.GetTotalLikesByDateRange(ctx, startDate, endDate)

		var growth float64
		if i > 0 {
			prevViews, _ := reel.reelRepo.GetTotalViewsByDateRange(ctx,
				startDate.Add(-interval), startDate)
			growth = utils.CalculateGrowthRate(views, prevViews)
		}

		dataPoints = append(dataPoints, model.GrowthDataPoint{
			Period: fmt.Sprintf("%s %d", periodType, i),
			Reels:  reels,
			Views:  views,
			Likes:  likes,
			Growth: growth,
		})
	}

	return dataPoints, nil
}

func (reel *reelInfoServiceImpl) getTrendingReels(ctx context.Context, limit int) ([]model.TrendingReel, error) {
	// Get recent reels with high engagement
	startDate := time.Now().AddDate(0, 0, -7) // Last 7 days
	recentReels, err := reel.reelRepo.GetRecentReelsWithEngagement(ctx, startDate, limit*2)
	if err != nil {
		return nil, err
	}

	var trendingReels []model.TrendingReel
	for _, reelData := range recentReels {
		score := utils.CalculateTrendingScore(
			reelData.Views, reelData.Likes, reelData.Comments,
			reelData.Shares, reelData.CreatedAt,
		)

		trendingReels = append(trendingReels, model.TrendingReel{
			ReelID:     reelData.ID,
			Title:      reelData.Title,
			Score:      score,
			Views:      reelData.Views,
			Likes:      reelData.Likes,
			Comments:   reelData.Comments,
			GrowthRate: reel.calculateReelGrowthRate(ctx, reelData.ID),
			CreatedAt:  reelData.CreatedAt,
		})
	}

	// Sort by trending score and limit
	for i := 0; i < len(trendingReels)-1; i++ {
		for j := 0; j < len(trendingReels)-i-1; j++ {
			if trendingReels[j].Score < trendingReels[j+1].Score {
				trendingReels[j], trendingReels[j+1] = trendingReels[j+1], trendingReels[j]
			}
		}
	}

	if len(trendingReels) > limit {
		trendingReels = trendingReels[:limit]
	}

	return trendingReels, nil
}

func (reel *reelInfoServiceImpl) getViralReels(ctx context.Context, limit int) ([]model.TrendingReel, error) {
	// Get reels with exceptional growth rates
	trendingReels, err := reel.getTrendingReels(ctx, limit*3)
	if err != nil {
		return nil, err
	}

	var viralReels []model.TrendingReel
	for _, trending := range trendingReels {
		// Consider viral if growth rate > 100% and high engagement
		if trending.GrowthRate > 100 && trending.Score > 1000 {
			viralReels = append(viralReels, trending)
		}
	}

	if len(viralReels) > limit {
		viralReels = viralReels[:limit]
	}

	return viralReels, nil
}

func (reel *reelInfoServiceImpl) calculateReelGrowthRate(ctx context.Context, reelID string) float64 {
	// Calculate growth rate based on recent views increase
	now := time.Now()
	recentViews, _ := reel.reelRepo.GetReelViewsByDateRange(ctx, reelID,
		now.AddDate(0, 0, -1), now)
	previousViews, _ := reel.reelRepo.GetReelViewsByDateRange(ctx, reelID,
		now.AddDate(0, 0, -2), now.AddDate(0, 0, -1))

	return utils.CalculateGrowthRate(recentViews, previousViews)
}

func (reel *reelInfoServiceImpl) getHotTopics(ctx context.Context, limit int) ([]string, error) {
	// Get trending topics from tags and content analysis
	trendingTags, err := reel.getTrendingTags(ctx, limit*2)
	if err != nil {
		return nil, err
	}

	var topics []string
	for _, tag := range trendingTags {
		topics = append(topics, tag.Tag)
		if len(topics) >= limit {
			break
		}
	}

	return topics, nil
}

func (reel *reelInfoServiceImpl) getTrendingTags(ctx context.Context, limit int) ([]model.TagStats, error) {
	startDate := time.Now().AddDate(0, 0, -7)
	tags, err := reel.reelRepo.GetTrendingTags(ctx, startDate, limit)
	if err != nil {
		return nil, err
	}

	var tagStats []model.TagStats
	for _, tagData := range tags {
		tagStats = append(tagStats, model.TagStats{
			Tag:        tagData.Tag,
			Count:      tagData.Count,
			GrowthRate: tagData.GrowthRate,
		})
	}

	return tagStats, nil
}

func (reel *reelInfoServiceImpl) getTopContributors(ctx context.Context, limit int) ([]model.UserStats, error) {
	startDate := time.Now().AddDate(0, 0, -30) // Last 30 days
	contributors, err := reel.reelRepo.GetTopContributors(ctx, startDate, limit)
	if err != nil {
		return nil, err
	}

	var userStats []model.UserStats
	for _, contributor := range contributors {
		userStats = append(userStats, model.UserStats{
			UserID:     contributor.UserID,
			Username:   contributor.Username,
			ReelsCount: contributor.ReelsCount,
			TotalViews: contributor.TotalViews,
			TotalLikes: contributor.TotalLikes,
			Engagement: utils.CalculateEngagementRate(
				contributor.TotalLikes, contributor.TotalViews, contributor.TotalComments),
		})
	}

	return userStats, nil
}

func (reel *reelInfoServiceImpl) getTopReelsByMetric(ctx context.Context, metric string, limit int) ([]model.ReelPerformance, error) {
	startDate := time.Now().AddDate(0, 0, -30) // Last 30 days
	topReels, err := reel.reelRepo.GetTopReelsByMetric(ctx, metric, startDate, limit)
	if err != nil {
		return nil, err
	}

	var performances []model.ReelPerformance
	for _, reelData := range topReels {
		score := utils.CalculatePerformanceScore(
			reelData.Views, reelData.Likes, reelData.Comments, reelData.Shares,
		)

		performances = append(performances, model.ReelPerformance{
			ReelID:    reelData.ID,
			Title:     reelData.Title,
			Views:     reelData.Views,
			Likes:     reelData.Likes,
			Comments:  reelData.Comments,
			Shares:    reelData.Shares,
			Score:     score,
			OwnerID:   reelData.OwnerID,
			CreatedAt: reelData.CreatedAt,
		})
	}

	return performances, nil
}

func (reel *reelInfoServiceImpl) generateTimeSeriesData(ctx context.Context, startDate, endDate time.Time, interval string) []model.TimeSeriesDataPoint {
	var dataPoints []model.TimeSeriesDataPoint

	var timeStep time.Duration
	switch interval {
	case "hour":
		timeStep = time.Hour
	case "day":
		timeStep = 24 * time.Hour
	default:
		timeStep = 24 * time.Hour
	}

	current := startDate
	for current.Before(endDate) {
		next := current.Add(timeStep)
		if next.After(endDate) {
			next = endDate
		}

		views, _ := reel.reelRepo.GetTotalViewsByDateRange(ctx, current, next)
		likes, _ := reel.reelRepo.GetTotalLikesByDateRange(ctx, current, next)
		comments, _ := reel.reelRepo.GetTotalCommentsByDateRange(ctx, current, next)
		shares, _ := reel.reelRepo.GetTotalSharesByDateRange(ctx, current, next)
		reels, _ := reel.reelRepo.CountReelsByDateRange(ctx, current, next)

		dataPoints = append(dataPoints, model.TimeSeriesDataPoint{
			Timestamp: current,
			Views:     views,
			Likes:     likes,
			Comments:  comments,
			Shares:    shares,
			Reels:     reels,
		})

		current = next
	}

	return dataPoints
}

func (reel *reelInfoServiceImpl) GetReelCommentByID(ctx context.Context, reelID string, commentID int, apiKey string, userInfo *model.JwtPayloadKc, limit int, cursor *string) (model.ReelCommentRepliesResponse, error) {
	var (
		start        = 0
		hasNext      = false
		nextCursor   string
		totalReplies int
	)

	replies := make([]model.ReelSimpleComment, 0)

	if cursor != nil && *cursor != "" {
		cursorInfo, err := pagination.DecodeReelsCursor(*cursor)
		if err != nil {
			return model.ReelCommentRepliesResponse{}, fmt.Errorf("invalid cursor: %w", err)
		}
		start = cursorInfo.Start
	}

	if limit <= 0 {
		limit = 10
	}
	var currentCursor *string
	var found bool

	for {
		comments, err := reel.ListCommentsByReelID(ctx, reelID, 50, currentCursor, apiKey, userInfo)
		if err != nil {
			return model.ReelCommentRepliesResponse{}, err
		}

		for _, comment := range comments.Comments {
			if comment.ID == commentID {
				totalReplies = len(comment.Replies)
				replies = comment.Replies
				found = true
				break
			}

			for _, reply := range comment.Replies {
				if reply.ReplyToCommentID != nil && *reply.ReplyToCommentID == commentID {
					replies = append(replies, reply)
				}
			}
		}

		if found || !comments.HasNext {
			break
		}

		currentCursor = &comments.NextCursor
	}

	totalReplies = len(replies)

	end := start + limit
	if end > len(replies) {
		end = len(replies)
	}

	if totalReplies-start > limit {
		hasNext = true
		lastItem := replies[end-1]
		nextCursor, _ = pagination.EncodeCursorForReels(
			pagination.CursorInfoForReels{
				ID:    string(lastItem.ID),
				Start: end,
			},
		)
	}

	if start < len(replies) {
		replies = replies[start:end]
	}
	return model.ReelCommentRepliesResponse{
		Replies:      replies,
		TotalComment: totalReplies,
		TotalCount:   len(replies),
		HasNext:      hasNext,
		NextCursor:   nextCursor,
	}, nil
}

func (reel *reelInfoServiceImpl) ListCommentsByReelID(ctx context.Context, reelID string, limit int, cursor *string, key string, userInfo *model.JwtPayloadKc) (*model.ReelCommentResponse, error) {
	var (
		err          error
		count        = 10
		start        = 0
		usersMapping []model.PeerTubeUserMapping
		userMapping  *model.PeerTubeUserMapping
		reelComment  []model.ReelComment
		token        *model.PeerTubeTokenResponse
		ptComments   *model.PeerTubeFlattenedCommentsResponse
		reelBaseInfo model.ReelBaseInfo
	)

	if limit != 0 {
		count = limit
	}

	if cursor != nil && *cursor != "" {
		cursorAct, err := pagination.DecodeReelsCursor(*cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		start = cursorAct.Start
	}

	if userInfo.Sub != uuid.Nil {
		userMapping, err = reel.peerTubeService.GetPeerTubeUserMapping(ctx, userInfo.Sub.String(), *userInfo)
	}

	if err != nil {
		return nil, err
	}

	if userMapping != nil {
		token, err = httpclient.NewPeerTubeClient().GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
		if err != nil {
			return nil, err
		}
	}

	reelBaseInfo, err = reel.reelRepo.FindOneByID(ctx, reelID, &bson.M{})
	if err != nil {
		return nil, err
	}

	if reelBaseInfo.PeerTubeVideoUUID == nil {
		return nil, fmt.Errorf("reel %s is not published on peer tube", reelID)
	}

	if token != nil {
		ptComments, err = httpclient.NewPeerTubeClient().GetFlattenedComments(ctx, *reelBaseInfo.PeerTubeVideoUUID, &token.AccessToken, start, count)
	} else {
		ptComments, err = httpclient.NewPeerTubeClient().GetFlattenedComments(ctx, *reelBaseInfo.PeerTubeVideoUUID, nil, start, count)
	}

	if err != nil {
		return nil, err
	}

	if len(ptComments.Comments) == 0 {
		return &model.ReelCommentResponse{Comments: make([]model.ReelComment, 0)}, nil
	}

	usersMapping, err = reel.peerTubeService.FindUsersMapping(ctx, ptComments.AccountIds)
	if err != nil {
		return nil, err
	}

	mappedUserIDAccountID := make(map[string]int)

	for _, userMappingInfo := range usersMapping {
		mappedUserIDAccountID[userMappingInfo.UserID] = userMappingInfo.AccountID
	}

	userIDs := make([]string, 0, len(usersMapping))
	for _, userMappingInfo := range usersMapping {
		userIDs = append(userIDs, userMappingInfo.UserID)
	}

	users, err := user.UserService().ListUserByIds(ctx, userIDs, key)

	if err != nil {
		return nil, err
	}

	mappedAccountUserInfo := make(map[int]model.AuthorBaseInfoDto)
	for _, userBaseInfo := range *users {
		if accountID, ok := mappedUserIDAccountID[userBaseInfo.ID.String()]; ok {
			mappedAccountUserInfo[accountID] = model.AuthorBaseInfoDto{
				ID:        userBaseInfo.ID,
				Email:     userBaseInfo.Email,
				FirstName: userBaseInfo.FirstName,
				LastName:  userBaseInfo.LastName,
				Avatar:    userBaseInfo.Avatar,
			}
		} else if userBaseInfo.ExternalID != nil {
			if externalID, ok := mappedUserIDAccountID[*userBaseInfo.ExternalID]; ok {
				parseID := uuid.MustParse(*userBaseInfo.ExternalID)
				mappedAccountUserInfo[externalID] = model.AuthorBaseInfoDto{
					ID:        parseID,
					Email:     userBaseInfo.Email,
					FirstName: userBaseInfo.FirstName,
					LastName:  userBaseInfo.LastName,
					Avatar:    userBaseInfo.Avatar,
				}
			}
		}
	}

	var (
		peerTubeReplies          []model.PeerTubeComment
		reelCommentNotifications []model.ReelNotification
		commentIds               []int
	)
	mappedAllComments := make(map[int]model.ReelSimpleComment)
	mappedCommentReplies := make(map[int][]model.ReelSimpleComment)

	for _, comment := range ptComments.Comments {
		commentInfo := reel.ConvertPeerTubeCommentToCommentReply(&comment.Comment)
		commentInfo.Commenter = mappedAccountUserInfo[comment.Comment.Account.ID]
		commentInfo.CommenterID = commentInfo.Commenter.ID.String()
		commentInfo.ReelID = reelID
		mappedAllComments[comment.Comment.ID] = commentInfo
		peerTubeReplies = append(peerTubeReplies, comment.Replies...)
		isOwner := userInfo.Sub.String() == commentInfo.CommenterID
		commentInfo.IsOwner = &isOwner
		reelComment = append(reelComment, model.ReelComment{
			ReelSimpleComment: commentInfo,
		})
		commentIds = append(commentIds, comment.Comment.ID)
	}
	for _, reply := range peerTubeReplies {
		commentInfo := reel.ConvertPeerTubeCommentToCommentReply(&reply)
		commentInfo.Commenter = mappedAccountUserInfo[reply.Account.ID]
		commentInfo.CommenterID = commentInfo.Commenter.ID.String()
		commentInfo.ReelID = reelID
		mappedCommentReplies[reply.ThreadID] = append(mappedCommentReplies[reply.ThreadID], commentInfo)
		isOwner := userInfo.Sub.String() == commentInfo.CommenterID
		commentInfo.IsOwner = &isOwner
		mappedAllComments[reply.ID] = commentInfo
		commentIds = append(commentIds, reply.ID)
	}

	if len(commentIds) > 0 {
		reelCommentNotifications, err = reel.reelRepo.ListCommentNotificationByCommentIds(ctx, commentIds, userInfo.Sub.String())
		if err != nil {
			return nil, err
		}
	}

	mappedNotification := make(map[int]model.ReelNotification)

	if len(reelCommentNotifications) > 0 {
		for _, notification := range reelCommentNotifications {
			parseInt, err := strconv.Atoi(notification.NotificationID.(string))
			if err == nil && parseInt != 0 {
				mappedNotification[parseInt] = notification
			}
		}
	}

	for i, comment := range reelComment {
		reelComment[i].Replies = append(comment.Replies, mappedCommentReplies[comment.ID]...)
		isRead := true
		if _, ok := mappedNotification[comment.ID]; ok {
			isRead = mappedNotification[comment.ID].Status == model.NotificationStatusRead
		}
		reelComment[i].IsRead = isRead
		isCmtOwner := userInfo.Sub.String() == comment.CommenterID
		comment.IsOwner = &isCmtOwner

		for j, reply := range reelComment[i].Replies {
			if reply.ReplyToCommentID != nil {
				if _, ok := mappedAllComments[*reply.ReplyToCommentID]; ok {
					replyTo, _ := mappedAllComments[*reply.ReplyToCommentID]
					isReadReplyTo := true
					if _, isSent := mappedNotification[replyTo.ID]; isSent {
						isReadReplyTo = mappedNotification[replyTo.ID].Status == model.NotificationStatusRead
					}
					replyTo.IsRead = isReadReplyTo
					isOwner := userInfo.Sub.String() == replyTo.CommenterID
					replyTo.IsOwner = &isOwner
					reelComment[i].Replies[j].ReplyToComment = &replyTo
				}
				isReadReply := true
				if _, ok := mappedNotification[reply.ID]; ok {
					isReadReply = mappedNotification[reply.ID].Status == model.NotificationStatusRead
				}
				reelComment[i].Replies[j].IsRead = isReadReply
				isOwner := userInfo.Sub.String() == reelComment[i].Replies[j].CommenterID
				reelComment[i].Replies[j].IsOwner = &isOwner
			}
		}
	}

	reelsResponse := model.ReelCommentResponse{
		Comments:     reelComment,
		HasNext:      false,
		NextCursor:   "",
		TotalComment: 0,
		TotalCount:   0,
	}

	reelsResponse.TotalComment = len(commentIds)
	reelsResponse.TotalCount = len(ptComments.Comments)
	if len(ptComments.Comments) > 0 {
		lastItem := ptComments.Comments[len(ptComments.Comments)-1]

		if ptComments.Total-start > len(ptComments.Comments) {
			reelsResponse.HasNext = true
			reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
				pagination.CursorInfoForReels{
					ID:    string(lastItem.Comment.ID),
					Start: start + count,
				},
			)
		}
	}

	return &reelsResponse, nil
}

func (reel *reelInfoServiceImpl) ConvertPeerTubeCommentToCommentReply(ptComment *model.PeerTubeComment) model.ReelSimpleComment {
	isOwner := false
	return model.ReelSimpleComment{
		ID:               ptComment.ID,
		Content:          ptComment.Text,
		ReplyToCommentID: &ptComment.InReplyToID,
		CreatedAt:        ptComment.CreatedAt,
		UpdatedAt:        ptComment.UpdatedAt,
		Replies:          int64(ptComment.TotalReplies),
		IsOwner:          &isOwner,
	}
}

func (reel *reelInfoServiceImpl) GetReelByIDForUser(ctx context.Context, reelID string, userID *string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error) {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, userInfo)
	if err != nil {
		return nil, err
	}

	reelResponse, err := reel.reelRepo.GetReelResponseFromDB(ctx, reelID, userID, apiKey, userMapping)
	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByIDForDashboard(ctx context.Context, reelID string, userID *string, apiKey string, status *string) (*model.ReelResponse, error) {
	var (
		reelResponse *model.ReelResponse
		err          error
		reelStats    model.ReelBaseStats
	)
	if status != nil {
		switch *status {
		case string(model.Pending), string(model.Rejected):
			{
				reelBaseInfo, err := reel.reelRepo.FindOnePendingByID(ctx, reelID, &bson.M{})
				if err == nil {
					reelResponse, err = reel.reelRepo.GetReelStatsFromDB(ctx, reelBaseInfo, userID, apiKey, nil)
					if err != nil {
						return nil, err
					}
				}
			}
		case string(model.ReelApprovingStatusApproved):
			{
				reelBaseInfo, err := reel.reelRepo.FindOnePendingByID(ctx, reelID, &bson.M{"status": model.Private, "approving_status": model.ReelApprovingStatusApproved})
				if err == nil {
					reelResponse, err = reel.reelRepo.GetReelStatsFromDB(ctx, reelBaseInfo, userID, apiKey, nil)
					if err != nil {
						return nil, err
					}
				}
			}
		case string(model.ReelApprovingStatusScheduled):
			{
				scheduledReel, err := reel.reelRepo.FindReelScheduleByReelID(ctx, reelID)
				if err == nil {
					reelBaseInfo, err := reel.reelRepo.FindOnePendingByID(ctx, scheduledReel.ReelID, &bson.M{"approving_status": model.ReelApprovingStatusApproved, "status": model.Private})
					if err != nil {
						return nil, err
					}
					reelBaseInfo.ApprovingStatus = model.ReelApprovingStatusScheduled
					return &model.ReelResponse{
						ReelBaseInfo:  reelBaseInfo,
						Likes:         0,
						TotalComments: 0,
						Dislikes:      0,
						Views:         0,
						Liked:         false,
					}, nil
				}
			}
		default:
			break
		}
	}

	if reelResponse != nil {
		if reelResponse.ApprovingStatus == model.ReelApprovingStatusPublished {
			reelStats, err = reel.reelRepo.StatsReelByID(ctx, reelResponse.ID, &bson.M{})
			if err != nil {
				return nil, err
			}
			reelResponse.Likes = reelStats.Likes
			reelResponse.TotalComments = reelStats.TotalComments
			reelResponse.Dislikes = reelStats.Dislikes
			reelResponse.Views = reelStats.Views
		}
		if reelResponse.IsInternalOwner != nil && *reelResponse.IsInternalOwner {
			owner, err := reel.userRepo.FindByID(ctx, reelResponse.OwnerID)
			if err != nil {
				return nil, err
			}
			reelResponse.Owner = &model.AuthorBaseInfoDto{
				ID:        uuid.MustParse(owner.ID),
				Email:     owner.Email,
				FirstName: owner.FirstName,
				LastName:  owner.LastName,
				Avatar:    owner.Avatar,
			}
		}
		return reelResponse, nil
	}

	reelResponse, err = reel.reelRepo.GetReelResponseFromDB(ctx, reelID, userID, apiKey, nil)
	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error) {
	var (
		wg            sync.WaitGroup
		err           error
		reelsResponse *model.ReelResponse
	)

	reelIsLiked := false
	totalUnreadComments := int64(0)
	oldestUnreadCommentID := int64(0)
	totalComments := int64(0)

	wg.Add(4)
	go func() {
		defer wg.Done()
		reelsResponse, err = reel.GetReelByIDForUser(ctx, reelID, &userID, apiKey, userInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		userIsLike := map[string]interface{}{}
		err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelID, userID, &userIsLike)
		if err != nil {
			return
		}
		reelIsLiked = userIsLike["is_liked"].(bool)
	}()
	go func() {
		defer wg.Done()
		totalComments, err = reel.reelRepo.GetTotalComments(ctx, reelID)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		totalUnreadComments, oldestUnreadCommentID, err = reel.reelRepo.CountUnreadComments(ctx, reelID, &userID, 0)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	reelsResponse.Liked = reelIsLiked
	reelOwner, _ := user.UserService().GetUserByID(ctx, reelsResponse.OwnerID, apiKey)

	if reelOwner != nil {
		reelsResponse.Owner = &model.AuthorBaseInfoDto{
			ID:        reelOwner.ID,
			Email:     reelOwner.Email,
			FirstName: reelOwner.FirstName,
			LastName:  reelOwner.LastName,
			Avatar:    reelOwner.Avatar,
		}
	}

	reelsResponse.Liked = reelIsLiked
	reelsResponse.TotalUnreadComments = totalUnreadComments
	reelsResponse.OldestUnreadComment = &oldestUnreadCommentID
	reelsResponse.TotalComments = int(totalComments)

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetMyReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error) {
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasNext: false,
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	params := model.PeerTubeListVideosParams{
		Sort:   "-createdAt",
		Count:  10,
		Search: cursorParams.Search,
	}

	if cursorParams.Limit != nil {
		params.Count = *cursorParams.Limit
	}

	if cursorParams.Cursor != nil && *cursorParams.Cursor != "" {
		params.Start = 0
		cursorAct, err := pagination.DecodeReelsCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		params.Start = cursorAct.Start
	}

	userMail := userMapping.PeerTubeUsername
	username := strings.Split(userMail, "@")[0]
	params.Username = &username

	filter := int(model.PTPublic)

	switch cursorParams.ApprovingStatus {
	case model.ReelApprovingStatusPending:
		filter = int(model.PTUnlisted)
	case model.ReelApprovingStatusRejected:
		filter = int(model.PTPrivate)
	default:
		filter = int(model.PTPublic)
	}

	if cursorParams.ApprovingStatus == "" {
		params.Privacy = nil
	} else {
		params.Privacy = &filter
	}

	//switch cursorParams.Status {
	//case model.Draft:
	//	filter = int(model.PTInternal)
	//case model.Rejected:
	//	filter = int(model.PTPrivate)
	//case model.Pending:
	//	filter = int(model.PTUnlisted)
	//default:
	//	break
	//}
	//params.Privacy = &filter

	isOwner := true
	cursorParams.IsOwner = &isOwner
	reelsResponse, err = reel.ReelsWithCursor(ctx, cursorParams, apiKey, &userID, userMapping)
	if err != nil {
		return nil, err
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForUser(ctx context.Context, userID *string, apiKey string, cursorParams model.ReelCursorParams, userInfo *model.JwtPayloadKc) (*model.ReelCursorResponse, error) {
	var (
		userMapping *model.PeerTubeUserMapping
		err         error
	)
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasNext: false,
	}

	if userInfo != nil && userID != nil {
		userMapping, err = reel.peerTubeService.GetPeerTubeUserMapping(ctx, *userID, *userInfo)
		if err != nil {
			global.Logger.Error("failed to get user mapping", zap.Error(err))
			return reelsResponse, nil
		}
	}

	cursorParams.ApprovingStatus = model.ReelApprovingStatusApproved
	cursorParams.Status = model.Published

	reelsResponse, err = reel.ReelsWithCursor(ctx, cursorParams, apiKey, userID, userMapping)
	if err != nil {
		return nil, err
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelPaginationParams, userInfo model.JwtPayloadKc) (*model.ReelPaginationResponse, error) {
	if cursorParams.PageSize == nil {
		pageSize := 10
		cursorParams.PageSize = &pageSize
	}

	if cursorParams.Page == nil {
		page := 1
		cursorParams.Page = &page
	}

	reelsResponse := &model.ReelPaginationResponse{
		Reels:    make([]model.ReelResponse, 0),
		Page:     *cursorParams.Page,
		PageSize: *cursorParams.PageSize,
	}

	offset := (*cursorParams.Page - 1) * *cursorParams.PageSize

	params := model.PeerTubeListVideosParams{
		Sort:   "-createdAt",
		Start:  offset,
		Count:  *cursorParams.PageSize,
		Search: cursorParams.Search,
	}

	if len(cursorParams.Tags) > 0 {
		params.Tags = cursorParams.Tags
	}

	filter := int(model.PTPublic)

	switch cursorParams.ApprovingStatus {
	case model.ReelApprovingStatusPending:
		filter = int(model.PTUnlisted)
	case model.ReelApprovingStatusRejected:
		filter = int(model.PTPrivate)
	default:
		filter = int(model.PTPublic)
	}

	if cursorParams.ApprovingStatus == "" {
		params.Privacy = nil
	} else {
		params.Privacy = &filter
	}

	switch cursorParams.Status {
	case model.Draft:
		filter = int(model.PTInternal)
	case model.Rejected:
		filter = int(model.PTPrivate)
	case model.Pending:
		filter = int(model.PTUnlisted)
	default:
		break
	}
	params.Privacy = &filter

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMappingForAdmin(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	listVideos, err := reel.peerTubeService.ListVideos(ctx, userMapping, params, apiKey)
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup

	listReels := make([]model.ReelResponse, len(listVideos.Data))

	wg.Add(len(listVideos.Data))
	for idx, video := range listVideos.Data {
		go func(video model.PeerTubeVideoItem) {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromDB(ctx, video.UUID, &userID, apiKey, userMapping)
			if err != nil {
				fmt.Println(err)
				return
			}
			listReels[idx] = *reelResponse
		}(video)
	}
	wg.Wait()

	reelsResponse.Reels = listReels

	reelsResponse.Total = listVideos.Total
	reelsResponse.TotalPage = (reelsResponse.Total + *cursorParams.PageSize - 1) / *cursorParams.PageSize

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetPendingReelsWithPagination(ctx context.Context, apiKey string, paginationParams model.ReelPaginationParams) (*model.ReelPaginationResponse, error) {
	if paginationParams.PageSize == nil {
		pageSize := 10
		paginationParams.PageSize = &pageSize
	}

	if paginationParams.Page == nil {
		page := 1
		paginationParams.Page = &page
	}

	reelsResponse := &model.ReelPaginationResponse{
		Reels:    make([]model.ReelResponse, 0),
		Page:     *paginationParams.Page,
		PageSize: *paginationParams.PageSize,
	}

	offset := (*paginationParams.Page - 1) * *paginationParams.PageSize

	filter := bson.M{}

	if paginationParams.Search != nil && *paginationParams.Search != "" {
		filter["$or"] = []bson.M{
			{"title": bson.M{"$regex": *paginationParams.Search, "$options": "i"}},
			{"description": bson.M{"$regex": *paginationParams.Search, "$options": "i"}},
			{"content": bson.M{"$regex": *paginationParams.Search, "$options": "i"}},
		}
	}

	if len(paginationParams.Tags) > 0 {
		filter["tags"] = bson.M{"$in": paginationParams.Tags}
	}

	filter["approving_status"] = model.ReelApprovingStatusPending

	if paginationParams.Status != "" {
		filter["status"] = paginationParams.Status
	}

	opts := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(*paginationParams.PageSize))

	sortField := "created_at"
	sortOrder := -1

	if paginationParams.Sort != nil && *paginationParams.Sort != "" {
		sortField = *paginationParams.Sort
	}

	if paginationParams.Sorted != nil {
		if *paginationParams.Sorted == model.ReelSortedASC {
			sortOrder = 1
		} else {
			sortOrder = -1
		}
	}

	opts.SetSort(bson.M{sortField: sortOrder})

	var (
		wg           sync.WaitGroup
		err          error
		pendingReels []model.ReelBaseInfo
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		total, err := reel.reelRepo.CountPendingReels(ctx, filter)
		if err != nil {
			err = fmt.Errorf("failed to count pending reels: %w", err)
			return
		}
		reelsResponse.Total = int(total)
	}()
	go func() {
		defer wg.Done()
		pendingReels, err = reel.reelRepo.FindPendingReelsWithPagination(ctx, filter, opts)
		if err != nil {
			err = fmt.Errorf("failed to fetch pending reels: %w", err)
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	listReels := make([]model.ReelResponse, len(pendingReels))

	wg.Add(len(pendingReels))
	for idx, pendingReel := range pendingReels {
		go func(idx int, pendingReel model.ReelBaseInfo) {
			defer wg.Done()

			reelResponse := &model.ReelResponse{
				ReelBaseInfo:  pendingReel,
				Likes:         0,
				Dislikes:      0,
				Views:         0,
				TotalComments: 0,
				Liked:         false,
			}

			if pendingReel.OwnerID != "" {
				owner, err := user.UserService().GetUserByID(ctx, pendingReel.OwnerID, apiKey)
				if err == nil {
					reelResponse.Owner = &model.AuthorBaseInfoDto{
						ID:        owner.ID,
						Email:     owner.Email,
						FirstName: owner.FirstName,
						LastName:  owner.LastName,
						Avatar:    owner.Avatar,
					}
				}
			}

			listReels[idx] = *reelResponse
		}(idx, pendingReel)
	}
	wg.Wait()

	var validReels []model.ReelResponse
	for _, reelInfo := range listReels {
		if reelInfo.ID != "" {
			validReels = append(validReels, reelInfo)
		}
	}

	reelsResponse.Reels = validReels
	reelsResponse.TotalPage = (reelsResponse.Total + *paginationParams.PageSize - 1) / *paginationParams.PageSize

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) ReelsWithCursor(ctx context.Context, params model.ReelCursorParams, apiKey string, userID *string, userMapping *model.PeerTubeUserMapping) (*model.ReelCursorResponse, error) {
	var (
		err error
	)
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasNext: false,
	}

	reelsResponse, err = reel.reelRepo.GetReelsFromDBWithCursor(ctx, params, userID, apiKey, userMapping)
	if err != nil {
		return nil, err
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) ReelsByIDs(ctx context.Context, ids []string) []*model.ReelResponse {
	reelsResponse, err := reel.reelRepo.GetReelsResponseFromDB(ctx, ids, nil, "", nil)
	if err != nil {
		return nil
	}
	return reelsResponse
}

func (reel *reelInfoServiceImpl) GetUserLikedReels(
	ctx context.Context,
	userID string,
	apiKey string,
	pagination interface{},
	userInfo model.JwtPayloadKc,
) (interface{}, error) {
	if cursorParams, ok := pagination.(model.ReelCursorParams); ok {
		return reel.getUserLikedReelsWithCursor(ctx, userID, apiKey, cursorParams, userInfo)
	}

	if pageParams, ok := pagination.(model.ReelPaginationParams); ok {
		return reel.getUserLikedReelsWithPagination(ctx, userID, apiKey, pageParams, userInfo)
	}

	return nil, errors.New("invalid pagination parameters")
}

func (reel *reelInfoServiceImpl) getUserLikedReelsWithPagination(
	ctx context.Context,
	userID string,
	apiKey string,
	pageParams model.ReelPaginationParams,
	userInfo model.JwtPayloadKc,
) (*model.ReelPaginationResponse, error) {
	page := 1
	if pageParams.Page != nil {
		page = *pageParams.Page
	}

	pageSize := 10
	if pageParams.PageSize != nil {
		pageSize = *pageParams.PageSize
	}

	reelsResponse, err := reel.getPaginatedUserLikedReels(ctx, userID, apiKey, page, pageSize, userInfo)
	if err != nil {
		return nil, err
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) getUserLikedReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error) {
	var wg sync.WaitGroup
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasNext: false,
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	pc := httpclient.NewPeerTubeClient()
	username := strings.Split(userMapping.PeerTubeUsername, "@")[0]
	tokenResp, err := pc.GetUserToken(ctx, username, userMapping.PeerTubePassword, userMapping.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user token: %w", err)
	}

	start := 0
	count := 10
	if cursorParams.Limit != nil && *cursorParams.Limit > 0 {
		count = *cursorParams.Limit
	}

	if cursorParams.Cursor != nil && *cursorParams.Cursor != "" {
		cursorInfo, err := pagination.DecodeReelsCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		start = cursorInfo.Start
	}

	userRatings, err := pc.GetUserRatings(ctx, username, "like", start, count, tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user ratings: %w", err)
	}

	wg.Add(len(userRatings.Data))
	for _, video := range userRatings.Data {
		go func(v model.PeerTubeVideoItem) {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromDB(ctx, v.UUID, &userID, apiKey, userMapping)
			fmt.Println(reelResponse, v.UUID)
			if err != nil {
				return
			}
			reelsResponse.Reels = append(reelsResponse.Reels, *reelResponse)
		}(video.Video)
	}
	wg.Wait()

	reelsResponse.Total = userRatings.Total

	if len(reelsResponse.Reels) > 0 {
		lastItem := reelsResponse.Reels[len(reelsResponse.Reels)-1]

		if reelsResponse.Total-start > len(reelsResponse.Reels) {
			reelsResponse.HasNext = true
			reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
				pagination.CursorInfoForReels{
					ID:    lastItem.ID,
					Start: start + count,
				},
			)
		}
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) getPaginatedUserLikedReels(ctx context.Context, userID string, apiKey string, page int, limit int, userInfo model.JwtPayloadKc) (*model.ReelPaginationResponse, error) {
	var wg sync.WaitGroup

	if page == 0 {
		limit = 10
		page = 1
	}

	reelsResponse := &model.ReelPaginationResponse{
		Reels:    make([]model.ReelResponse, 0),
		Page:     page,
		PageSize: limit,
	}

	offset := (page - 1) * limit

	params := model.PeerTubeListVideosParams{
		Sort:  "-createdAt",
		Start: offset,
		Count: limit,
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	pc := httpclient.NewPeerTubeClient()
	username := strings.Split(userMapping.PeerTubeUsername, "@")[0]
	tokenResp, err := pc.GetUserToken(ctx, username, userMapping.PeerTubePassword, userMapping.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user token: %w", err)
	}

	userRatings, err := pc.GetUserRatings(ctx, username, "like", params.Start, params.Count, tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user ratings: %w", err)
	}

	wg.Add(len(userRatings.Data))
	for _, video := range userRatings.Data {
		go func(v model.PeerTubeVideoItem) {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromDB(ctx, v.UUID, &userID, apiKey, userMapping)
			if err != nil {
				return
			}
			reelsResponse.Reels = append(reelsResponse.Reels, *reelResponse)
		}(video.Video)
	}
	wg.Wait()

	reelsResponse.Total = userRatings.Total

	if len(reelsResponse.Reels) > 0 {
		if reelsResponse.Total-params.Start > len(reelsResponse.Reels) {
			reelsResponse.TotalPage = (reelsResponse.Total + limit - 1) / limit
		}
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) CountReelsByApprovingStatus(ctx context.Context, approvingStatus model.ReelApprovingStatus, filter bson.M) (int64, error) {
	switch approvingStatus {
	case model.ReelApprovingStatusRejected, model.ReelApprovingStatusPending:
		return reel.reelRepo.CountPendingReels(ctx, filter)
	case model.ReelApprovingStatusScheduled:
		return reel.reelRepo.CountReelSchedules(ctx, filter)
	case model.ReelApprovingStatusPublished:
		filter["status"] = model.Published
		filter["approving_status"] = model.ReelApprovingStatusApproved
		return reel.reelRepo.CountReels(ctx, filter)
	case model.ReelApprovingStatusApproved:
		filter["status"] = model.Private
		filter["approving_status"] = model.ReelApprovingStatusApproved
		filter["scheduled_at"] = nil
		return reel.reelRepo.CountPendingReels(ctx, filter)
	default:
		return reel.reelRepo.CountPendingReels(ctx, filter)
	}
}

func (reel *reelInfoServiceImpl) findReelsByApprovingStatus(ctx context.Context, approvingStatus model.ReelApprovingStatus, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error) {
	var (
		listReels []model.ReelBaseInfo
	)
	switch approvingStatus {
	case model.ReelApprovingStatusScheduled:
		scheduledReels, err := reel.reelRepo.FindReelSchedules(ctx, filter, opts)
		if err != nil {
			return nil, err
		}
		res := reel.reelsMapper.SchedulesToReelsBaseInfo(ctx, scheduledReels)
		listReels = append(listReels, res...)
		break
	case model.ReelApprovingStatusPublished:
		filter["status"] = model.Published
		filter["approving_status"] = model.ReelApprovingStatusApproved
		res, err := reel.reelRepo.FindReelsWithPagination(ctx, filter, opts)
		if err != nil {
			return nil, err
		}
		listReels = append(listReels, res...)
		break
	case model.ReelApprovingStatusApproved:
		filter["status"] = model.Private
		filter["approving_status"] = model.ReelApprovingStatusApproved
		filter["scheduled_at"] = nil
		res, err := reel.reelRepo.FindPendingReelsWithPagination(ctx, filter, opts)
		if err != nil {
			return nil, err
		}
		listReels = append(listReels, res...)
		break
	default:
		res, err := reel.reelRepo.FindPendingReelsWithPagination(ctx, filter, opts)
		if err != nil {
			return nil, err
		}
		listReels = append(listReels, res...)
	}

	return listReels, nil
}
