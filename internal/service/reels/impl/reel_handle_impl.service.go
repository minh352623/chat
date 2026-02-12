package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/mapper"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	categories2 "ecom/internal/service/categories"
	dtos2 "ecom/internal/service/categories/dtos"
	"ecom/internal/service/crawler"
	"ecom/internal/service/logs"
	"ecom/internal/service/peertube"
	"ecom/internal/service/r2"
	"ecom/internal/service/r2/dtos"
	"ecom/internal/service/reels"
	"ecom/internal/utils"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	// MaxTags defines the maximum number of tags allowed
	MaxTags = 5
	// MediaTypeImage defines the media type for images
	MediaTypeImage = "image"
	// MediaTypeAudio defines the media type for audio
	MediaTypeAudio = "audio"
	// DefaultInternalOwnerValue sets the default value for internal owner
	DefaultInternalOwnerValue = true
)

type reelHandlerServiceImpl struct {
	reelRepo        repo.IReelRepository
	peerTubeService peertube.IPeerTubeService
	userRepo        repo.IUserRepository
	reelsMapper     mapper.IReelsMapper
}

func NewReelHandlerServiceImpl(
	reelRepo repo.IReelRepository,
	peerTubeService peertube.IPeerTubeService,
	userRepo repo.IUserRepository,
	reelsMapper mapper.IReelsMapper,
) reels.IReelHandlerService {
	return &reelHandlerServiceImpl{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
		userRepo:        userRepo,
		reelsMapper:     reelsMapper,
	}
}

func NewReelDashboardHandlerServiceImpl(
	reelRepo repo.IReelRepository,
	peerTubeService peertube.IPeerTubeService,
	userRepo repo.IUserRepository,
	reelsMapper mapper.IReelsMapper,
) reels.IReelDashboardHandlerService {
	return &reelHandlerServiceImpl{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
		userRepo:        userRepo,
		reelsMapper:     reelsMapper,
	}
}

func (rhs *reelHandlerServiceImpl) CreateArticleForUser(ctx context.Context, owner model.JwtPayloadKc, args model.CreateArticleForUserArgs, apiKey string) (*model.ReelResponse, error) {
	g, gCtx := errgroup.WithContext(ctx)

	var (
		applicationInfo *types.ApplicationDto
		totalReels      int64
		ownerMapping    *model.PeerTubeUserMapping
	)

	g.Go(func() error {
		var err error
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationByKey(gCtx, apiKey)
		if err != nil {
			return fmt.Errorf("failed to get application info: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		err = reels.ReelCacheService().GetTotalReels(gCtx, &totalReels)
		if err != nil {
			return fmt.Errorf("failed to get total reels: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		ownerMapping, err = rhs.peerTubeService.GetOrCreatePeerTubeUser(gCtx, owner)
		if err != nil {
			return fmt.Errorf("failed to get or create PeerTube user: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		slog.Error("concurrent operations failed", "error", err, "user_id", owner.Sub)
		return nil, err
	}

	tags, err := rhs.processTagsForReel(args.Tags, []*types.ApplicationDto{applicationInfo}, []dtos2.Category{})
	if err != nil {
		return nil, fmt.Errorf("failed to process tags: %w", err)
	}

	if args.Thumbnail != nil {
		if err := rhs.validateMediaURLs(args.Media, *args.Thumbnail); err != nil {
			return nil, fmt.Errorf("media validation failed: %w", err)
		}
	}

	if err := rhs.validateSound(args.Sound, applicationInfo.MaxFileSize); err != nil {
		return nil, fmt.Errorf("sound validation failed: %w", err)
	}

	reelBaseInfo := rhs.buildArticleBaseInfo(ownerMapping.UserID, args, tags)

	mediaItems, err := rhs.buildMediaItems(args.Media)
	if err != nil {
		return nil, fmt.Errorf("failed to build media items: %w", err)
	}
	reelBaseInfo.Media = mediaItems

	if args.Thumbnail != nil {
		reelBaseInfo.Thumbnail = model.Media{
			URL:  *args.Thumbnail,
			Type: MediaTypeImage,
		}
	} else {
		reelBaseInfo.Thumbnail = model.Media{
			URL:  reelBaseInfo.Media[0].URL,
			Type: MediaTypeImage,
		}
	}

	if args.Sound != "" {
		reelBaseInfo.Sound = model.Media{
			URL:  args.Sound,
			Type: MediaTypeAudio,
		}
	}

	result, err := rhs.createReelBaseInfoPendingRecord(ctx, reelBaseInfo)
	if err != nil {
		slog.Error("failed to create pending article reel",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID,
			"title", reelBaseInfo.Title)
		return nil, fmt.Errorf("failed to create reel record: %w", err)
	}

	if err := rhs.createReelLogEntry(ctx, owner, reelBaseInfo); err != nil {
		slog.Warn("failed to create log entry for article",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID)
	}

	slog.Info("article created successfully",
		"user_id", owner.Sub,
		"reel_id", result.ID,
		"title", result.Title,
		"status", result.Status)

	return &result, nil
}

func (rhs *reelHandlerServiceImpl) CreateArticle(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelForDashboardArgs, apiKey string) (*model.ReelResponse, error) {
	g, gCtx := errgroup.WithContext(ctx)

	var (
		applicationInfo *types.ApplicationDto
		totalReels      int64
		ownerMapping    *model.PeerTubeUserMapping
	)

	g.Go(func() error {
		var err error
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationByKey(gCtx, apiKey)
		if err != nil {
			return fmt.Errorf("failed to get application info: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		err := reels.ReelCacheService().GetTotalReels(gCtx, &totalReels)
		if err != nil {
			return fmt.Errorf("failed to get total reels: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		ownerMapping, err = rhs.peerTubeService.GetOrCreatePeerTubeUser(gCtx, owner)
		if err != nil {
			return fmt.Errorf("failed to get or create PeerTube user: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		slog.Error("concurrent operations failed", "error", err, "user_id", owner.Sub)
		return nil, err
	}

	userID := ownerMapping.UserID

	tags, err := rhs.processTagsForReel(args.Tags, []*types.ApplicationDto{applicationInfo}, []dtos2.Category{})
	if err != nil {
		return nil, fmt.Errorf("failed to process tags: %w", err)
	}

	if len(args.Media) == 0 {
		return nil, fmt.Errorf("media is required for article")
	}

	for _, mediaURL := range args.Media {
		if !utils.IsImageURL(mediaURL) {
			return nil, fmt.Errorf("article media must be image URLs, invalid URL: %s", mediaURL)
		}
	}

	if args.Thumbnail != nil && !utils.IsImageURL(*args.Thumbnail) {
		return nil, fmt.Errorf("thumbnail must be an image URL")
	}

	if args.Sound != "" {
		if !utils.ValidateBase64Size(args.Sound, applicationInfo.MaxFileSize) {
			return nil, fmt.Errorf("sound size exceeds limit")
		}

		_, err := utils.ValidateBase64Audio(args.Sound)
		if err != nil {
			return nil, fmt.Errorf("invalid sound file: %w", err)
		}
	}

	reelBaseInfo := rhs.buildReelBaseInfoForDashboard(userID, args, model.PostArticleType, tags, []string{apiKey}, []string{})

	mediaItems, err := rhs.buildMediaItems(args.Media)
	if err != nil {
		return nil, fmt.Errorf("failed to build media items: %w", err)
	}
	reelBaseInfo.Media = mediaItems

	if args.Thumbnail != nil {
		reelBaseInfo.Thumbnail = model.Media{
			URL:  *args.Thumbnail,
			Type: MediaTypeImage,
		}
	} else {
		reelBaseInfo.Thumbnail = model.Media{
			URL:  reelBaseInfo.Media[0].URL,
			Type: MediaTypeImage,
		}
	}

	if args.Sound != "" {
		reelBaseInfo.Sound = model.Media{
			URL:  args.Sound,
			Type: MediaTypeAudio,
		}
	}

	result, err := rhs.createReelBaseInfoPendingRecord(ctx, reelBaseInfo)
	if err != nil {
		slog.Error("failed to create pending article reel",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID,
			"title", reelBaseInfo.Title)
		return nil, fmt.Errorf("failed to create reel record: %w", err)
	}

	if err := rhs.createReelLogEntry(ctx, owner, reelBaseInfo); err != nil {
		slog.Warn("failed to create log entry for article",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID)
	}

	slog.Info("article created successfully",
		"user_id", owner.Sub,
		"reel_id", result.ID,
		"title", result.Title,
		"status", result.Status)

	return &result, nil
}

func (rhs *reelHandlerServiceImpl) CreateReelForDashboard(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelForDashboardArgs, apiKeys []string) (*model.ReelResponse, error) {
	var (
		reelBaseInfo     model.ReelBaseInfo
		applicationInfos []*types.ApplicationDto
		err              error
		ownerMapping     *model.PeerTubeUserMapping
		categories       []dtos2.Category
	)

	totalReels := int64(0)

	if len(apiKeys) == 0 {
		return nil, fmt.Errorf("at least one API key is required")
	}

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var validApps []*types.ApplicationDto
		var firstError error

		appResults := make(chan struct {
			appInfo *types.ApplicationDto
			err     error
		}, len(apiKeys))

		for _, key := range apiKeys {
			go func(apiKey string) {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("recovered from panic in application info goroutine",
							"error", r,
							"api_key", apiKey)
					}
				}()
				_, appInfo, err := application.ApplicationInfo().GetApplicationByKey(gCtx, apiKey)
				appResults <- struct {
					appInfo *types.ApplicationDto
					err     error
				}{appInfo, err}
			}(key)
		}

		for i := 0; i < len(apiKeys); i++ {
			result := <-appResults
			if result.err == nil && result.appInfo != nil {
				validApps = append(validApps, result.appInfo)
			}
			if firstError == nil && result.err != nil {
				firstError = result.err
			}
		}

		if len(validApps) > 0 {
			applicationInfos = validApps
		} else if firstError != nil {
			return fmt.Errorf("failed to get application info: %w", firstError)
		}
		return nil
	})

	g.Go(func() error {
		err = reels.ReelCacheService().GetTotalReels(gCtx, &totalReels)
		if err != nil {
			return fmt.Errorf("failed to get total reels: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		res, err := categories2.CategoryInfo().GetAllCategoriesActive(gCtx, &dtos2.CategoryPaginationParams{})
		if err != nil {
			return fmt.Errorf("failed to get categories: %w", err)
		}
		categories = res.Categories
		return nil
	})

	g.Go(func() error {
		ownerMapping, err = peertube.PeerTubeService().GetPeerTubeUserMapping(gCtx, owner.Sub.String(), owner)
		if err != nil {
			return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
		}
		return nil
	})

	if err = g.Wait(); err != nil {
		slog.Error("concurrent operations failed", "error", err, "user_id", owner.Sub)
		return nil, err
	}

	userID := owner.Sub.String()

	tags, err := rhs.processTagsForReel(args.Tags, applicationInfos, categories)
	if err != nil {
		return nil, fmt.Errorf("failed to process tags: %w", err)
	}

	if len(args.Media) == 0 {
		return nil, fmt.Errorf("media is required")
	}
	if !utils.IsVideoURL(args.Media[0]) {
		return nil, fmt.Errorf("media is not a valid url")
	}
	if args.Thumbnail != nil && !utils.IsVideoURL(args.Media[0]) {
		return nil, fmt.Errorf("thumbnail is not a valid url")
	}

	platforms := rhs.buildPlatformsList(applicationInfos)
	listCategories := rhs.buildCategoriesList(args.Categories, categories)
	reelBaseInfo = rhs.buildReelBaseInfoForDashboard(userID, args, model.PostReelType, tags, platforms, listCategories)

	if args.CrawlerID != nil {
		reelBaseInfo.CrawlerID = args.CrawlerID
	}

	importReq := rhs.buildPeerTubeImportRequest(args, tags, ownerMapping)
	reelBaseInfo.Metadata = &importReq

	reelBaseInfo.Media = []model.Media{{
		Type: "video",
		URL:  args.Media[0],
	}}

	if args.Thumbnail != nil {
		reelBaseInfo.Thumbnail = model.Media{
			URL:  *args.Thumbnail,
			Type: "image",
		}
	}

	result, err := rhs.createReelBaseInfoPendingRecord(ctx, reelBaseInfo)
	if err != nil {
		slog.Error("failed to create pending reel",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID,
			"title", reelBaseInfo.Title)
		return nil, fmt.Errorf("failed to create reel record: %w", err)
	}

	logEntry := utils.CreateLogEntryFromReel(owner, model.LogActionCreateReel, &reelBaseInfo, model.LogStatusSuccess, nil)
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		slog.Warn("failed to create log entry for reel",
			"error", err,
			"user_id", owner.Sub,
			"reel_id", reelBaseInfo.ID)
	}

	return &result, nil
}

func (rhs *reelHandlerServiceImpl) createReelBaseInfoRecord(ctx context.Context, reelBaseInfo model.ReelBaseInfo, peerTubeVideoUUID string) (model.ReelResponse, error) {
	var (
		reelStats model.ReelBaseStats
		wg        sync.WaitGroup
		err       error
	)
	if reelBaseInfo.IsAllowComment == false {
	} else {
		reelBaseInfo.IsAllowComment = true
	}

	reelBaseInfo.PeerTubeVideoUUID = &peerTubeVideoUUID
	if reelBaseInfo.ID == "" {
		reelBaseInfo.ID = uuid.NewString()
	}

	wg.Add(2)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create reel base info goroutine", "error", r)
				err = fmt.Errorf("panic in create reel base info: %v", r)
			}
		}()
		defer wg.Done()
		reelBaseInfo, err = rhs.reelRepo.CreateReelBaseInfo(ctx, reelBaseInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create reel base stats goroutine", "error", r)
				err = fmt.Errorf("panic in create reel base stats: %v", r)
			}
		}()
		defer wg.Done()
		reelStats, err = rhs.reelRepo.CreateReelBaseStats(ctx, model.ReelBaseStats{
			ReelID:        peerTubeVideoUUID,
			Likes:         0,
			Dislikes:      0,
			Views:         0,
			TotalComments: 0,
		})
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return model.ReelResponse{}, err
	}

	return model.ReelResponse{
		ReelBaseInfo:  reelBaseInfo,
		Likes:         reelStats.Likes,
		Dislikes:      reelStats.Dislikes,
		Views:         reelStats.Views,
		TotalComments: reelStats.TotalComments,
	}, nil
}

func (rhs *reelHandlerServiceImpl) createArticleBaseInfoRecord(ctx context.Context, reelBaseInfo model.ReelBaseInfo) (model.ReelResponse, error) {
	var (
		reelStats model.ReelBaseStats
		wg        sync.WaitGroup
		err       error
	)

	if reelBaseInfo.IsAllowComment == false {
	} else {
		reelBaseInfo.IsAllowComment = true
	}

	wg.Add(2)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create article base info goroutine", "error", r)
				err = fmt.Errorf("panic in create article base info: %v", r)
			}
		}()
		defer wg.Done()
		reelBaseInfo, err = rhs.reelRepo.CreateReelBaseInfo(ctx, reelBaseInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create article base stats goroutine", "error", r)
				err = fmt.Errorf("panic in create article base stats: %v", r)
			}
		}()
		defer wg.Done()
		reelStats, err = rhs.reelRepo.CreateReelBaseStats(ctx, model.ReelBaseStats{
			ReelID:        reelBaseInfo.ID,
			Likes:         0,
			Dislikes:      0,
			Views:         0,
			TotalComments: 0,
		})
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return model.ReelResponse{}, err
	}

	return model.ReelResponse{
		ReelBaseInfo:  reelBaseInfo,
		Likes:         reelStats.Likes,
		Dislikes:      reelStats.Dislikes,
		Views:         reelStats.Views,
		TotalComments: reelStats.TotalComments,
	}, nil
}

func (rhs *reelHandlerServiceImpl) createReelBaseInfoPendingRecord(ctx context.Context, reelBaseInfo model.ReelBaseInfo) (model.ReelResponse, error) {
	var (
		reelStats model.ReelBaseStats
		wg        sync.WaitGroup
		err       error
	)

	if reelBaseInfo.IsAllowComment == false {
	} else {
		reelBaseInfo.IsAllowComment = true
	}

	wg.Add(2)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create pending reel info goroutine", "error", r)
				err = fmt.Errorf("panic in create pending reel info: %v", r)
			}
		}()
		defer wg.Done()
		reelBaseInfo, err = rhs.reelRepo.CreateReelBaseInfoPendingRecord(ctx, reelBaseInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in create pending reel stats goroutine", "error", r)
				err = fmt.Errorf("panic in create pending reel stats: %v", r)
			}
		}()
		defer wg.Done()
		reelStats, err = rhs.reelRepo.CreateReelBaseStats(ctx, model.ReelBaseStats{
			ReelID:        reelBaseInfo.ID,
			Likes:         0,
			Dislikes:      0,
			Views:         0,
			TotalComments: 0,
		})
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return model.ReelResponse{}, err
	}

	// Mark crawler video as approved if CrawlerID is not nil
	if reelBaseInfo.CrawlerID != nil && *reelBaseInfo.CrawlerID != "" {
		crawlerID, parseErr := strconv.Atoi(*reelBaseInfo.CrawlerID)
		if parseErr != nil {
			global.Logger.Error("Failed to parse crawler ID",
				zap.String("crawler_id", *reelBaseInfo.CrawlerID),
				zap.Error(parseErr))
		} else {
			approvalReq := model.MarkVideoApprovedRequest{
				Approved: true,
			}
			_, approvalErr := crawler.CrawlerService().MarkVideoAsApproved(ctx, crawlerID, approvalReq)
			if approvalErr != nil {
				global.Logger.Error("Failed to mark crawler video as approved",
					zap.Int("crawler_id", crawlerID),
					zap.Error(approvalErr))
			} else {
				global.Logger.Info("Successfully marked crawler video as approved",
					zap.Int("crawler_id", crawlerID))
			}
		}
	}

	return model.ReelResponse{
		ReelBaseInfo:  reelBaseInfo,
		Likes:         reelStats.Likes,
		Dislikes:      reelStats.Dislikes,
		Views:         reelStats.Views,
		TotalComments: reelStats.TotalComments,
	}, nil
}

func (rhs *reelHandlerServiceImpl) MigratePeerTubeVideosToMongo(ctx context.Context, apiKey string) (int, int, error) {
	const pageSize = 100

	migrated := 0
	failed := 0
	start := 0
	total := -1

	for total == -1 || start < total {
		params := model.PeerTubeListVideosParams{
			Start: start,
			Count: pageSize,
			Sort:  "-createdAt",
		}

		listResp, err := rhs.peerTubeService.ListVideos(ctx, nil, params, apiKey)
		if err != nil {
			return migrated, failed, err
		}
		if listResp == nil {
			return migrated, failed, fmt.Errorf("peertube list videos returned nil")
		}

		total = listResp.Total
		if len(listResp.Data) == 0 {
			break
		}

		for _, video := range listResp.Data {
			reelResp, err := rhs.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, nil, apiKey, nil)
			if err != nil {
				failed += 1
				global.Logger.Error("failed to get reel response from peertube", zap.String("uuid", video.UUID), zap.Error(err))
				continue
			}

			_, err = rhs.createReelBaseInfoRecord(ctx, reelResp.ReelBaseInfo, *reelResp.PeerTubeVideoUUID)

			err = rhs.reelRepo.UpdateReelBaseStats(ctx, model.ReelBaseStats{
				ReelID:        reelResp.ID,
				Likes:         reelResp.Likes,
				Dislikes:      reelResp.Dislikes,
				TotalComments: reelResp.TotalComments,
				Views:         reelResp.Views,
			})

			if err != nil {
				failed += 1
				global.Logger.Error("failed to create reel base info", zap.String("uuid", video.UUID), zap.Error(err))
				continue
			}

			migrated += 1
		}

		start += pageSize
	}

	return migrated, failed, nil
}

func (rhs *reelHandlerServiceImpl) ApprovingReelStatusForDashboard(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelResponse, *model.ApprovedReelsBaseInfo, error) {
	var (
		err              error
		newApproveRecord model.ApprovedReelsBaseInfo
	)
	reelResponse := model.ReelResponse{
		ReelBaseInfo: model.ReelBaseInfo{},
	}

	totalReels := int64(0)

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalReels(ctx, &totalReels)
	})
	g.Go(func() error {
		reelResponse.ReelBaseInfo, err = rhs.reelRepo.FindOnePendingByID(ctx, args.ReelID, &bson.M{})
		if err != nil || reelResponse.ReelBaseInfo.ID == "" || reelResponse.ReelBaseInfo.ApprovingStatus != model.ReelApprovingStatusPending || reelResponse.ReelBaseInfo.Status != model.Private {
			return fmt.Errorf("reel %s is already update %s", args.ReelID, reelResponse.ReelBaseInfo.ApprovingStatus)
		}
		return nil
	})
	if err = g.Wait(); err != nil {
		return &reelResponse, nil, err
	}

	if args.UpdateReels != nil {
		res, err := rhs.UpdatePendingReel(ctx, userID, *args.UpdateReels, reelResponse.ReelBaseInfo.Platforms[0], args.ReelID, bson.M{})
		if err != nil {
			return &reelResponse, nil, err
		}
		reelResponse.ReelBaseInfo = res.ReelBaseInfo
	}

	approvedReelStatusArgs := model.ApprovedReelsBaseInfo{
		ReelID:          reelResponse.ReelBaseInfo.ID,
		ApprovingStatus: args.ApprovingStatus,
		ApprovedBy:      userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		ID:              bson.NewObjectID(),
	}

	reelResponse.ReelBaseInfo.ApprovingStatus = args.ApprovingStatus
	isInternalOwner := true
	approvedReelStatusArgs.ReelID = reelResponse.ReelBaseInfo.ID
	reelResponse.ReelBaseInfo.IsInternalOwner = &isInternalOwner

	g2, _ := errgroup.WithContext(ctx)
	g2.Go(func() error {
		newApproveRecord, err = rhs.reelRepo.NewApprovedReelRecord(ctx, approvedReelStatusArgs)
		return err
	})
	g2.Go(func() error {
		if args.Reason != nil {
			reelResponse.ReelBaseInfo.Reason = args.Reason
		}
		return rhs.reelRepo.UpdatePendingReelForDashboard(ctx, args.ReelID, reelResponse.ReelBaseInfo)
	})
	if err = g2.Wait(); err != nil {
		return &reelResponse, nil, err
	}

	if err != nil {
		return &reelResponse, nil, err
	}

	return &reelResponse, &newApproveRecord, nil
}

func (rhs *reelHandlerServiceImpl) ImportVideoWithTokenRetry(ctx context.Context, metadata model.PeerTubeImportRequest, tokenResp *model.PeerTubeTokenResponse, pc *httpclient.PeerTubeClient) (*model.PeerTubeImportResponse, error) {
	importResp, err := peertube.PeerTubeService().ImportVideoByURL(ctx, metadata, tokenResp.AccessToken)
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "PeerTube API error (401)") || strings.Contains(errStr, "invalid_token") || strings.Contains(errStr, "Token is invalid") {
			_ = pc.ClearAdminTokenCache(ctx)
			freshTokenResp, tokenErr := pc.GetAdminToken(ctx)
			if tokenErr != nil {
				return nil, fmt.Errorf("failed to refresh admin token: %w", tokenErr)
			}
			importResp, err = peertube.PeerTubeService().ImportVideoByURL(ctx, metadata, freshTokenResp.AccessToken)
			if err != nil {
				return nil, fmt.Errorf("failed to import video after token refresh: %w", err)
			}
			*tokenResp = *freshTokenResp
		} else {
			return nil, fmt.Errorf("failed to import video: %w", err)
		}
	}

	if importResp == nil {
		return nil, fmt.Errorf("import response is nil")
	}

	return importResp, nil
}

func (rhs *reelHandlerServiceImpl) PublishedReelForDashboard(ctx context.Context, reelID string) (*model.ReelBaseInfo, error) {
	var (
		tokenResp    *model.PeerTubeTokenResponse
		err          error
		pc           = httpclient.NewPeerTubeClient()
		reelResponse model.ReelResponse
	)

	totalReels := int64(0)
	reelBaseInfo := model.ReelBaseInfo{}

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		tokenResp, err = pc.GetAdminToken(ctx)
		return err
	})
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalReels(ctx, &totalReels)
	})
	g.Go(func() error {
		reelBaseInfo, err = rhs.reelRepo.FindOnePendingByID(ctx, reelID, &bson.M{"approving_status": model.ReelApprovingStatusApproved})
		return err
	})
	if err = g.Wait(); err != nil {
		return &reelBaseInfo, err
	}

	if err != nil || reelBaseInfo.ID == "" || reelBaseInfo.Status == model.Published {
		return &reelBaseInfo, fmt.Errorf("reel %s is already published %s", reelID, reelBaseInfo.ApprovingStatus)
	}
	_, appInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, reelBaseInfo.Platforms[0])
	if err != nil {
		return &reelBaseInfo, err
	}

	importResp := &model.PeerTubeImportResponse{}
	peertubeVideoUUID := ""

	switch reelBaseInfo.Type {
	case model.PostArticleType:
		{
			userMapping, err := peertube.PeerTubeService().GetPeerTubeUserMapping(ctx, reelBaseInfo.OwnerID)
			if err != nil {
				return &reelBaseInfo, fmt.Errorf("failed to get PeerTube user mapping: %w", err)
			}

			userToken, err := httpclient.NewPeerTubeClient().GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
			if err != nil {
				return &reelBaseInfo, fmt.Errorf("failed to get admin token: %w", err)
			}

			importReq := model.PeerTubeImportRequest{
				TargetURL: fmt.Sprintf("%s/assets/%s", global.Config.Directus.Url, *appInfo.DefaultMedia),
				ChannelID: userMapping.PeerTubeChannelIDs[0],
				Name:      reelBaseInfo.Title,
				Privacy:   int(model.PTPublic),
				NSFW:      false,
			}
			importResp, err = rhs.ImportVideoWithTokenRetry(ctx, importReq, userToken, pc)
			if err != nil {
				return &reelBaseInfo, fmt.Errorf("failed to get admin token: %w", err)
			}

			var imageDtos []dtos.R2UploadFromURLDto
			for i, mediaURL := range reelBaseInfo.Media {
				if !utils.IsImageURL(mediaURL.URL) {
					global.Logger.Error("Invalid image URL in article media", zap.String("url", mediaURL.URL))
					continue
				}
				imageDtos = append(imageDtos, dtos.R2UploadFromURLDto{
					URL:  mediaURL.URL,
					Name: fmt.Sprintf("article_%s_%d_%s", reelBaseInfo.Title, i, strings.ReplaceAll(time.Now().String(), " ", "")),
				})
			}

			if len(imageDtos) > 0 {
				_, uploadResponse, err := r2.R2Service().UploadFromURL(ctx, fmt.Sprintf("articles-%s", strings.ReplaceAll(time.Now().String(), " ", "")), imageDtos)
				if err != nil {
					global.Logger.Error("Failed to upload article images to R2", zap.Error(err))
					return &reelBaseInfo, err
				}

				var updatedMedia []model.Media
				for i, image := range uploadResponse {
					updatedMedia = append(updatedMedia, model.Media{
						URL:  image.Url,
						Type: "image",
					})
					if i < len(reelBaseInfo.Media) {
						reelBaseInfo.Media[i].URL = image.Url
					}
				}
				reelBaseInfo.Media = updatedMedia
			}

			if reelBaseInfo.Sound.URL != "" {
				contentType, err := utils.ValidateBase64Audio(reelBaseInfo.Sound.URL)
				if err != nil {
					return &reelBaseInfo, fmt.Errorf("invalid sound file: %w", err)
				}

				soundImageDto := model.ImageDto{
					Key:    fmt.Sprintf("article_sound_%s_%s", strings.ReplaceAll(reelBaseInfo.Title, " ", "_"), strings.ReplaceAll(time.Now().String(), " ", "")),
					Base64: reelBaseInfo.Sound.URL,
				}

				var fileExtension string
				switch contentType {
				case "audio/mpeg", "audio/mp3":
					fileExtension = ".mp3"
				case "audio/wav", "audio/wave", "audio/x-wav":
					fileExtension = ".wav"
				case "audio/ogg":
					fileExtension = ".ogg"
				case "audio/webm":
					fileExtension = ".webm"
				default:
					fileExtension = ".mp3"
				}

				soundImageDto.Key += fileExtension

				_, uploadResponse, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf("article-sounds-%s", strings.ReplaceAll(time.Now().String(), " ", "")), []model.ImageDto{soundImageDto})
				if err != nil {
					global.Logger.Error("Failed to upload article sound to R2", zap.Error(err))
					return &reelBaseInfo, fmt.Errorf("failed to upload sound: %w", err)
				}

				if len(uploadResponse) > 0 {
					reelBaseInfo.Sound.URL = uploadResponse[0].Url
					reelBaseInfo.Sound.Type = "audio"
				}
			}

			if reelBaseInfo.Thumbnail.URL != "" && utils.IsImageURL(reelBaseInfo.Thumbnail.URL) {
				var thumbArgs []dtos.R2UploadFromURLDto
				thumbArgs = append(thumbArgs, dtos.R2UploadFromURLDto{
					URL:  reelBaseInfo.Thumbnail.URL,
					Name: fmt.Sprintf("article_thumbnail_%s_%s", reelBaseInfo.Title, strings.ReplaceAll(time.Now().String(), " ", "")),
				})
				_, uploadThumbnailResponse, err := r2.R2Service().UploadFromURL(ctx, fmt.Sprintf("articles-%s", strings.ReplaceAll(time.Now().String(), " ", "")), thumbArgs)
				if err != nil {
					global.Logger.Error("Failed to upload article thumbnail to R2", zap.Error(err))
					return &reelBaseInfo, err
				}
				if len(uploadThumbnailResponse) > 0 {
					reelBaseInfo.Thumbnail.URL = uploadThumbnailResponse[0].Url
					reelBaseInfo.Thumbnail.Type = "image"
				}
			} else {
				reelBaseInfo.Thumbnail.URL = reelBaseInfo.Media[0].URL
				reelBaseInfo.Thumbnail.Type = reelBaseInfo.Media[0].Type
			}
			peertubeVideoUUID = importResp.Video.UUID
		}
		break
	default:
		{
			importResp, err = rhs.ImportVideoWithTokenRetry(ctx, *reelBaseInfo.Metadata, tokenResp, pc)
			if err != nil {
				return &reelBaseInfo, fmt.Errorf("failed to import video in PublishedReelForDashboard: %w", err)
			}
			videoDetails, err := peertube.PeerTubeService().WaitForVideoReady(ctx, importResp.Video.UUID, tokenResp.AccessToken)

			if err != nil {
				return &reelBaseInfo, fmt.Errorf("failed to wait for video ready in ApprovingReelStatusForDashboard: %w", err)
			}

			downloadURL := ""
			if videoDetails != nil && len(videoDetails.StreamingPlaylists) > 0 && len(videoDetails.StreamingPlaylists[0].Files) > 0 {
				downloadURL = videoDetails.StreamingPlaylists[0].Files[0].FileDownloadURL
				reelBaseInfo.Media = []model.Media{
					{
						URL:         videoDetails.PlaylistURL,
						Type:        "video",
						Duration:    &videoDetails.Duration,
						Poster:      fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.PreviewPath),
						DownloadURL: fmt.Sprintf("%s", downloadURL),
					},
				}
				reelBaseInfo.Thumbnail = model.Media{
					URL:  fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.ThumbnailPath),
					Type: "image",
				}
				peertubeVideoUUID = importResp.Video.UUID
			}
		}
		break
	}

	if err != nil {
		global.Logger.Error("Failed to import video", zap.Error(err))
		return &reelBaseInfo, err
	}

	reelBaseInfo.Status = model.Published
	reelBaseInfo.UpdatedAt = time.Now()
	reelResponse, err = rhs.createReelBaseInfoRecord(ctx, reelBaseInfo, peertubeVideoUUID)
	if err != nil {
		global.Logger.Error("failed to create reel base info", zap.Error(err))
	}
	err = rhs.reelRepo.UpdatePendingReelForDashboard(ctx, reelID, reelBaseInfo)
	rhs.reelRepo.UpdateReelScheduleByReelID(ctx, reelID, bson.M{"status": model.ReelScheduleStatusPublished, "updated_at": time.Now()})
	if err != nil {
		return &reelBaseInfo, err
	}
	reelBaseInfo = reelResponse.ReelBaseInfo

	return &reelBaseInfo, nil
}

func (rhs *reelHandlerServiceImpl) ApprovingArticleStatusForDashboard(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelBaseInfo, *model.ApprovedReelsBaseInfo, error) {
	var (
		wg               sync.WaitGroup
		err              error
		newApproveRecord model.ApprovedReelsBaseInfo
		reelBaseInfo     model.ReelBaseInfo
		categories       []dtos2.Category
		applicationInfo  []types.ApplicationDto
		userMapping      *model.PeerTubeUserMapping
		userToken        *model.PeerTubeTokenResponse
	)

	totalReels := int64(0)

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalReels(ctx, &totalReels)
	})
	g.Go(func() error {
		reelBaseInfo, err = rhs.reelRepo.FindOnePendingByID(ctx, args.ReelID, &bson.M{"approving_status": model.ReelApprovingStatusPending, "type": model.PostArticleType})
		return err
	})
	g.Go(func() error {
		listCategories, err := categories2.CategoryInfo().GetAllCategoriesActive(ctx, &dtos2.CategoryPaginationParams{})
		if err == nil {
			categories = listCategories.Categories
			return nil
		}
		return err
	})
	g.Go(func() error {
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationsWithPagination(ctx, &types.GetAcademicYearWithPaginationParams{})
		return err
	})
	g.Go(func() error {
		userMapping, err = peertube.PeerTubeService().GetPeerTubeUserMappingForAdmin(ctx, userID)
		return err
	})
	g.Go(func() error {
		userToken, err = httpclient.NewPeerTubeClient().GetAdminToken(ctx)
		return err
	})
	if err = g.Wait(); err != nil {
		return nil, nil, err
	}

	if reelBaseInfo.ID == "" {
		return nil, nil, fmt.Errorf("article reel %s not found or already processed", args.ReelID)
	}

	if err != nil {
		return nil, nil, err
	}

	approvedReelStatusArgs := model.ApprovedReelsBaseInfo{
		ReelID:          args.ReelID,
		ApprovingStatus: args.ApprovingStatus,
		ApprovedBy:      userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		ID:              bson.NewObjectID(),
	}

	mappedCategories := make(map[string]bool)

	for _, category := range categories {
		if _, ok := mappedCategories[category.Slug]; !ok {
			mappedCategories[category.Slug] = true
		}
	}

	if len(args.Categories) > 0 {
		for _, category := range args.Categories {
			if _, ok := mappedCategories[category]; ok {
				reelBaseInfo.Categories = append(reelBaseInfo.Categories, category)
			}
		}
	}

	var (
		imageDtos       []dtos.R2UploadFromURLDto
		defaultURLMedia string
	)

	mappedApiKey := make(map[string]types.ApplicationDto)
	for _, appInfo := range applicationInfo {
		if _, ok := mappedApiKey[appInfo.ApiKey]; !ok {
			mappedApiKey[appInfo.ApiKey] = appInfo
		}
	}

	for _, tag := range reelBaseInfo.Tags {
		if _, appInfo := mappedApiKey[strings.ReplaceAll(tag, "#", "")]; appInfo {
			if mappedApiKey[strings.ReplaceAll(tag, "#", "")].DefaultMedia != nil {
				defaultURLMedia = fmt.Sprintf("%s/assets/%s", global.Config.Directus.Url, *mappedApiKey[strings.ReplaceAll(tag, "#", "")].DefaultMedia)
			}
		}
	}

	if defaultURLMedia == "" {
		return nil, nil, fmt.Errorf("default url media is not set on setting dashboard")
	}
	isUploadMediaOnPeertube := false

	for i, mediaURL := range reelBaseInfo.Media {
		if !utils.IsImageURL(mediaURL.URL) {
			global.Logger.Error("Invalid image URL in article media", zap.String("url", mediaURL.URL))
			continue
		}
		imageDtos = append(imageDtos, dtos.R2UploadFromURLDto{
			URL:  mediaURL.URL,
			Name: fmt.Sprintf("article_%s_%d_%s", reelBaseInfo.Title, i, strings.ReplaceAll(time.Now().String(), " ", "")),
		})
		if !isUploadMediaOnPeertube {
			importReq := model.PeerTubeImportRequest{
				TargetURL: defaultURLMedia,
				ChannelID: userMapping.PeerTubeChannelIDs[0],
				Name:      reelBaseInfo.Title,
				Privacy:   int(model.PTPublic),
				NSFW:      false,
			}

			importResp, err := reels.ReelHandlerService().ImportVideoWithTokenRetry(ctx, importReq, userToken, httpclient.NewPeerTubeClient())
			if err != nil {
				global.Logger.Error("Failed to import video", zap.Error(err),
					zap.String("schedule_id", reelBaseInfo.ID),
					zap.String("user_id", reelBaseInfo.OwnerID),
				)
				continue
			}
			reelBaseInfo.ID = importResp.Video.UUID
			reelBaseInfo.PeerTubeVideoUUID = &importResp.Video.UUID
			isUploadMediaOnPeertube = true
		}
	}

	if len(imageDtos) > 0 {
		_, uploadResponse, err := r2.R2Service().UploadFromURL(ctx, fmt.Sprintf("articles-%s", strings.ReplaceAll(time.Now().String(), " ", "")), imageDtos)
		if err != nil {
			global.Logger.Error("Failed to upload article images to R2", zap.Error(err))
			return nil, nil, err
		}

		var updatedMedia []model.Media
		for i, image := range uploadResponse {
			updatedMedia = append(updatedMedia, model.Media{
				URL:  image.Url,
				Type: "image",
			})
			if i < len(reelBaseInfo.Media) {
				reelBaseInfo.Media[i].URL = image.Url
			}
		}
		reelBaseInfo.Media = updatedMedia
	}

	apiKeys := rhs.GetApiKeyFromReelTags(applicationInfo, reelBaseInfo.Tags)
	reelBaseInfo.Platforms = apiKeys

	if reelBaseInfo.Thumbnail.URL != "" && utils.IsImageURL(reelBaseInfo.Thumbnail.URL) {
		var thumbArgs []dtos.R2UploadFromURLDto
		thumbArgs = append(thumbArgs, dtos.R2UploadFromURLDto{
			URL:  reelBaseInfo.Thumbnail.URL,
			Name: fmt.Sprintf("article_thumbnail_%s_%s", reelBaseInfo.Title, strings.ReplaceAll(time.Now().String(), " ", "")),
		})
		_, uploadThumbnailResponse, err := r2.R2Service().UploadFromURL(ctx, fmt.Sprintf("articles-%s", strings.ReplaceAll(time.Now().String(), " ", "")), thumbArgs)
		if err != nil {
			global.Logger.Error("Failed to upload article thumbnail to R2", zap.Error(err))
			return nil, nil, err
		}
		if len(uploadThumbnailResponse) > 0 {
			reelBaseInfo.Thumbnail.URL = uploadThumbnailResponse[0].Url
			reelBaseInfo.Thumbnail.Type = "image"
		}
	} else {
		reelBaseInfo.Thumbnail.URL = reelBaseInfo.Media[0].URL
		reelBaseInfo.Thumbnail.Type = reelBaseInfo.Media[0].Type
	}

	if reelBaseInfo.Sound.URL != "" {
		contentType, err := utils.ValidateBase64Audio(reelBaseInfo.Sound.URL)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid sound file: %w", err)
		}

		soundImageDto := model.ImageDto{
			Key:    fmt.Sprintf("article_sound_%s_%s", strings.ReplaceAll(reelBaseInfo.Title, " ", "_"), strings.ReplaceAll(time.Now().String(), " ", "")),
			Base64: reelBaseInfo.Sound.URL,
		}

		var fileExtension string
		switch contentType {
		case "audio/mpeg", "audio/mp3":
			fileExtension = ".mp3"
		case "audio/wav", "audio/wave", "audio/x-wav":
			fileExtension = ".wav"
		case "audio/ogg":
			fileExtension = ".ogg"
		case "audio/webm":
			fileExtension = ".webm"
		default:
			fileExtension = ".mp3"
		}

		soundImageDto.Key += fileExtension

		_, uploadResponse, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf("article-sounds-%s", strings.ReplaceAll(time.Now().String(), " ", "")), []model.ImageDto{soundImageDto})
		if err != nil {
			global.Logger.Error("Failed to upload article sound to R2", zap.Error(err))
			return nil, nil, fmt.Errorf("failed to upload sound: %w", err)
		}

		if len(uploadResponse) > 0 {
			reelBaseInfo.Sound.URL = uploadResponse[0].Url
			reelBaseInfo.Sound.Type = "audio"
		}
	}

	isInternalOwner := true
	reelBaseInfo.ApprovingStatus = model.ReelApprovingStatusApproved
	reelBaseInfo.IsInternalOwner = &isInternalOwner

	_, err = rhs.createArticleBaseInfoRecord(ctx, reelBaseInfo)
	if err != nil {
		global.Logger.Error("failed to create approved article reel", zap.Error(err))
		return nil, nil, err
	}

	totalReels += 1

	logEntry := utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: uuid.MustParse(userID)}, model.LogActionApproveReel, &reelBaseInfo, model.LogStatusSuccess, nil)

	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
	}
	reelBaseInfo.ApprovingStatus = args.ApprovingStatus

	wg.Add(3)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in cache total reels goroutine", "error", r)
				err = fmt.Errorf("panic in cache total reels: %v", r)
			}
		}()
		defer wg.Done()
		err = reels.ReelCacheService().CacheTotalReels(ctx, totalReels)
		if err != nil {
			slog.Error("failed to cache total reels", "error", err)
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in new approved reel record goroutine", "error", r)
				err = fmt.Errorf("panic in new approved reel record: %v", r)
			}
		}()
		defer wg.Done()
		newApproveRecord, err = rhs.reelRepo.NewApprovedReelRecord(ctx, approvedReelStatusArgs)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in update pending reel goroutine", "error", r)
				err = fmt.Errorf("panic in update pending reel: %v", r)
			}
		}()
		defer wg.Done()
		err = rhs.reelRepo.UpdatePendingReelForDashboard(ctx, args.ReelID, reelBaseInfo)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, nil, err
	}

	return &reelBaseInfo, &newApproveRecord, nil
}

func (rhs *reelHandlerServiceImpl) MarkAllReelNotificationsAsRead(ctx context.Context, reelID string, userID string) (int64, error) {
	return rhs.reelRepo.MarkAllReelNotificationsAsRead(ctx, reelID, userID)
}

func (rhs *reelHandlerServiceImpl) MarkCommentNotificationAsRead(ctx context.Context, commentIDs []int, userID string) error {
	return rhs.reelRepo.MarkCommentNotificationAsRead(ctx, commentIDs, userID)
}

func (rhs *reelHandlerServiceImpl) UnLikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error {
	totalLikes := int64(0)
	approvingStatus := string(model.ReelApprovingStatusPublished)
	reelBaseInfo, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, reelID, &userID, key, &approvingStatus)

	if err != nil {
		return err
	}

	err = reels.ReelCacheService().GetTotalLikes(ctx, &totalLikes)

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user: %w", err)
	}
	isLike := false
	cachedIsLiked := map[string]interface{}{}
	if err := reels.ReelCacheService().GetCachedIsLiked(ctx, reelID, userID, &cachedIsLiked); err == nil {
		isLike = cachedIsLiked["is_liked"].(bool)
	}

	if !isLike {
		return nil
	}
	err = reels.ReelCacheService().CachedIsLiked(ctx, reelID, false, userID)

	totalLikes -= 1
	if _, err := rhs.reelRepo.IncReelBaseStats(ctx, reelID, bson.M{"likes": -1}); err != nil {
		global.Logger.Error("failed to update reel stats", zap.String("reel_id", reelID), zap.Error(err))
		return err
	}
	if totalLikes >= 0 {
		err = reels.ReelCacheService().CacheTotalLikes(ctx, totalLikes)
		if err != nil {
			return err
		}
	} else {
		err = reels.ReelCacheService().CacheTotalLikes(ctx, 0)
		if err != nil {
			return err
		}
	}

	logEntry := utils.CreateLogEntryFromReel(userInfo, model.LogActionUnlikeReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusSuccess, nil)
	logEntry.After.(map[string]interface{})["is_liked"] = false
	logs.LogService().CreateLog(ctx, logEntry)

	return nil
}

func (rhs *reelHandlerServiceImpl) LikeReel(ctx context.Context, reelID string, userID string, key string, userInfo model.JwtPayloadKc) error {
	totalLikes := int64(0)
	var (
		err      error
		logEntry model.Log
	)
	reelBaseInfo := &model.ReelResponse{}

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalLikes(ctx, &totalLikes)
	})
	g.Go(func() error {
		approvingStatus := string(model.ReelApprovingStatusPublished)
		reelBaseInfo, err = reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, reelID, &userID, key, &approvingStatus)
		return err
	})

	if err = g.Wait(); err != nil {
		//errStr := err.Error()
		//logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionLikeReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
		//logs.LogService().CreateLog(ctx, logEntry)
		return err
	}

	if err != nil {
		errStr := err.Error()
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionLikeReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
		logs.LogService().CreateLog(ctx, logEntry)
		return fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	isLike := false
	cachedIsLiked := map[string]interface{}{}
	if err := reels.ReelCacheService().GetCachedIsLiked(ctx, reelID, userID, &cachedIsLiked); err == nil {
		isLike = cachedIsLiked["is_liked"].(bool)
	}

	if isLike {
		return nil
	}

	err = reels.ReelCacheService().CachedIsLiked(ctx, reelID, true, userID)

	totalLikes += 1
	if _, err := rhs.reelRepo.IncReelBaseStats(ctx, reelID, bson.M{"likes": 1}); err != nil {
		global.Logger.Error("failed to update reel stats", zap.String("reel_id", reelID), zap.Error(err))
	}
	err = reels.ReelCacheService().CacheTotalLikes(ctx, totalLikes)
	if err != nil {
		errStr := err.Error()
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionLikeReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
		logs.LogService().CreateLog(ctx, logEntry)
		return err
	}

	// Log the like action for stats dashboard
	logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionLikeReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusSuccess, nil)
	logEntry.After.(map[string]interface{})["is_liked"] = true
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for approve reel", zap.Error(err))
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) CreateReel(ctx context.Context, owner model.JwtPayloadKc, args model.CreateReelArgs, apiKey string) (*model.ReelResponse, error) {
	var (
		reelBaseInfo    model.ReelBaseInfo
		applicationInfo *types.ApplicationDto
		err             error
		ownerMapping    *model.PeerTubeUserMapping
	)

	totalReels := int64(0)

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
		return err
	})
	g.Go(func() error {
		return reels.ReelCacheService().GetTotalReels(ctx, &totalReels)
	})
	g.Go(func() error {
		ownerMapping, err = rhs.peerTubeService.GetOrCreatePeerTubeUser(ctx, owner)
		return err
	})
	if err = g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to get Reels: %w", err)
	}

	userID := owner.Sub.String()
	if len(args.Media) > 0 {
		file := args.Media[0]
		if !utils.ValidateBase64Size(file.StrBase64, applicationInfo.MaxFileSize) {
			return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
		}
	} else {
		return nil, fmt.Errorf("media is required")
	}
	if args.Thumbnail.StrBase64 != "" {
		if !utils.ValidateBase64Size(args.Thumbnail.StrBase64, applicationInfo.MaxFileSize) {
			return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
		}
	}
	if args.Sound != "" {
		if !utils.ValidateBase64Size(args.Sound, applicationInfo.MaxFileSize) {
			return &model.ReelResponse{}, fmt.Errorf("sound size exceeds limit")
		}
	}

	var tags []string
	if len(args.Tags) > 0 {
		tagMap := make(map[string]bool)
		for _, tag := range args.Tags {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tagLower := strings.ToLower(tag)
				if !tagMap[tagLower] {
					tagMap[tagLower] = true
				}
			}
		}
		tags = make([]string, 0, len(tagMap))
		for tag := range tagMap {
			tags = append(tags, tag)
			if len(tags) >= 5 {
				break
			}
		}
	}
	tags = append(tags, fmt.Sprintf("#%s", applicationInfo.Slug))

	reelBaseInfo = model.ReelBaseInfo{
		OwnerID:            userID,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Title:              args.Title,
		Type:               model.PostReelType,
		Description:        args.Description,
		Content:            args.Content,
		Tags:               tags,
		Status:             args.Status,
		Participants:       []string{},
		IsAllowComment:     args.IsAllowComment,
		ScheduledAt:        args.ScheduledAt,
		NotificationStatus: model.NotificationSendStatusSent,
	}

	if args.ApprovedStatus != nil {
		reelBaseInfo.ApprovingStatus = *args.ApprovedStatus
	} else {
		reelBaseInfo.ApprovingStatus = model.ReelApprovingStatusPending
	}

	fileName := *args.Media[0].Filename

	ptStatus := model.PTUnlisted

	if reelBaseInfo.ApprovingStatus == model.ReelApprovingStatusApproved {
		ptStatus = model.PTPublic
	}

	baseReq := model.PeerTubeBaseVideoUploadRequest{
		Video:           args.Media[0].ByteFile,
		Name:            reelBaseInfo.Title,
		Description:     reelBaseInfo.Content,
		Privacy:         ptStatus,
		Tags:            reelBaseInfo.Tags,
		WaitTranscoding: true,
		FileName:        fileName,
		FileSize:        int64(len(args.Media[0].ByteFile)),
		Support:         reelBaseInfo.Description,
		ThumbnailFile:   args.Thumbnail,
		IsAllowComment:  reelBaseInfo.IsAllowComment,
	}

	switch args.Status {
	case model.Draft:
		baseReq.Privacy = model.PTInternal
	default:
		break
	}

	if len(args.Media) == 0 {
		return nil, fmt.Errorf("media is required")
	}

	if uploadResp, err := rhs.UploadToPeerTube(ctx, baseReq, owner); err == nil {
		totalReels += 1
		//time.Sleep(7 * time.Second)
		result, err := rhs.reelRepo.GetReelResponseFromPeerTube(ctx, uploadResp.Video.UUID, &userID, apiKey, ownerMapping)
		if err != nil {
			return nil, err
		}
		err = reels.ReelCacheService().CacheTotalReels(ctx, totalReels)
		if err != nil {
			return nil, err
		}
		result.ReelBaseInfo.OwnerID = userID
		result.ReelBaseInfo.Thumbnail = result.Thumbnail
		result.ReelBaseInfo.Title = result.Title
		result.ReelBaseInfo.Description = result.Description
		_, err = rhs.createReelBaseInfoRecord(ctx, result.ReelBaseInfo, uploadResp.Video.UUID)
		if err != nil {
			global.Logger.Error("failed to create reel base info", zap.Error(err))
			//return nil, err
		}

		logEntry := utils.CreateLogEntryFromReel(owner, model.LogActionCreateReel, &reelBaseInfo, model.LogStatusSuccess, nil)

		if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
			global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
		}

		return result, nil
	} else {
		return nil, err
	}
}

func (rhs *reelHandlerServiceImpl) UploadToPeerTube(ctx context.Context, baseReq model.PeerTubeBaseVideoUploadRequest, owner model.JwtPayloadKc) (*model.VideoUploadResponse, error) {
	userMapping, err := rhs.peerTubeService.GetOrCreatePeerTubeUser(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	uploadReq := model.PeerTubeVideoUploadRequest{
		ChannelID:       userMapping.PeerTubeChannelIDs[0],
		Name:            baseReq.Name,
		FileName:        baseReq.FileName,
		FileSize:        baseReq.FileSize,
		Description:     baseReq.Description,
		Support:         baseReq.Support,
		Privacy:         baseReq.Privacy,
		Category:        baseReq.Category,
		Tags:            baseReq.Tags,
		CommentsPolicy:  baseReq.CommentsPolicy,
		WaitTranscoding: baseReq.WaitTranscoding,
	}

	if baseReq.IsAllowComment {
		uploadReq.CommentsPolicy = 1
	} else {
		uploadReq.CommentsPolicy = 0
	}

	if baseReq.ThumbnailFile.StrBase64 != "" {
		uploadReq.ThumbnailFile = baseReq.ThumbnailFile
	}

	videoResp, err := rhs.peerTubeService.UploadVideoPeerTube(ctx, baseReq.Video, userMapping, uploadReq)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to PeerTube: %w", err)
	}

	return videoResp, nil
}

func (rhs *reelHandlerServiceImpl) UpdateReelForAdmin(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error {
	userMapping, err := rhs.peerTubeService.GetPeerTubeUserMapping(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	updateReq := rhs.BuildPeerTubeUpdateRequest(args)

	switch args.Status {
	case model.Draft:
		updateReq.Privacy = model.PTInternal
	default:
		break
	}

	reelBaseInfo, err := rhs.reelRepo.GetReelResponseFromDB(ctx, reelID, &userID, apiKey, userMapping)
	if err != nil {
		return err
	}

	if err := rhs.peerTubeService.UpdateVideoInPeerTube(ctx, *reelBaseInfo.PeerTubeVideoUUID, updateReq, userMapping); err != nil {
		return fmt.Errorf("failed to update video in PeerTube: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) UpdateReelsStatus(ctx context.Context, userInfo model.JwtPayloadKc, reelIDs []string, status model.ReelStatus) error {
	userMapping, err := rhs.peerTubeService.GetPeerTubeUserMapping(ctx, userInfo.Sub.String())
	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	var privacy model.PeerTubeVideoPrivacy
	switch status {
	case model.Published:
		privacy = model.PTPublic
	case model.Draft:
		privacy = model.PTInternal
	case model.Private:
		privacy = model.PTPrivate
	case model.Deleted:
		privacy = model.PTPrivate
	default:
		privacy = model.PTInternal
	}

	for _, reelID := range reelIDs {
		updateReq := model.PeerTubeVideoUpdateRequest{
			Privacy: privacy,
		}

		if err := rhs.peerTubeService.UpdateVideoInPeerTube(ctx, reelID, updateReq, userMapping); err != nil {
			return fmt.Errorf("failed to update video %s in PeerTube: %w", reelID, err)
		}

		reelBaseInfo, err := rhs.reelRepo.FindOneByID(ctx, reelID, &bson.M{})
		if err != nil {
			return fmt.Errorf("failed to find reel %s: %w", reelID, err)
		}

		logEntry := utils.CreateLogEntryFromReel(userInfo, model.LogActionApproveReel, &reelBaseInfo, model.LogStatusSuccess, nil)

		logEntry.Before.(map[string]interface{})["status"] = reelBaseInfo.Status
		logEntry.After.(map[string]interface{})["status"] = status

		if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
			global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
		}

		reelBaseInfo.Status = status
		reelBaseInfo.UpdatedAt = time.Now()

		if err := rhs.reelRepo.UpdateReelByID(ctx, reelID, reelBaseInfo); err != nil {
			return fmt.Errorf("failed to update reel %s in database: %w", reelID, err)
		}
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) UpdateReelForUser(ctx context.Context, userID string, args model.UpdateReelArgs, apiKey string, reelID string) error {
	var (
		wg          sync.WaitGroup
		userMapping *model.PeerTubeUserMapping
		appInfo     *types.ApplicationDto
		err         error
	)

	wg.Add(2)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in get peerTube user mapping goroutine", "error", r)
				err = fmt.Errorf("panic in get peerTube user mapping: %v", r)
			}
		}()
		defer wg.Done()
		userMapping, err = rhs.peerTubeService.GetPeerTubeUserMapping(ctx, userID)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in get application info for update goroutine", "error", r)
				err = fmt.Errorf("panic in get application info for update: %v", r)
			}
		}()
		defer wg.Done()
		_, appInfo, err = application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	if len(args.Media) > 0 {
		if !utils.ValidateBase64Size(args.Media[0], appInfo.MaxFileSize) {
			return fmt.Errorf("media size exceeds limit")
		}
	}

	if args.Thumbnail.StrBase64 != "" {
		if !utils.ValidateBase64Size(args.Thumbnail.StrBase64, appInfo.MaxFileSize) {
			return fmt.Errorf("thumbnail size exceeds limit")
		}
	}

	updateReq := rhs.BuildPeerTubeUpdateRequest(args)

	reelResponse, err := rhs.reelRepo.GetReelResponseFromDB(ctx, reelID, &userID, apiKey, nil)
	if err != nil {
		return err
	}

	if err := rhs.peerTubeService.UpdateVideoInPeerTube(ctx, *reelResponse.PeerTubeVideoUUID, updateReq, userMapping); err != nil {
		return fmt.Errorf("failed to update video in PeerTube: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) UpdatePendingReel(ctx context.Context, userID string, args model.UpdateReelDTO, apiKey string, reelID string, b bson.M) (*model.ReelResponse, error) {
	var (
		reelResponse     *model.ReelResponse
		reelBaseInfo     model.ReelBaseInfo
		err              error
		categories       []dtos2.Category
		applicationInfo  *types.ApplicationDto
		applicationInfos []types.ApplicationDto
		platforms        []string
		listCategory     []string
		tags             []string
	)

	g, _ := errgroup.WithContext(ctx)
	g.Go(func() error {
		res, err := categories2.CategoryInfo().GetAllCategoriesActive(ctx, &dtos2.CategoryPaginationParams{})
		if err != nil {
			return err
		}
		categories = res.Categories
		return nil
	})
	g.Go(func() error {
		_, applicationInfo, err = application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)
		return err
	})
	g.Go(func() error {
		reelBaseInfo, err = rhs.reelRepo.FindOnePendingByID(ctx, reelID, &b)
		return err
	})
	g.Go(func() error {
		_, applicationInfos, err = application.ApplicationInfo().GetApplicationInfo(ctx, &types.GetAcademicYearWithPaginationParams{})
		return err
	})
	if err = g.Wait(); err != nil {
		return nil, err
	}

	mappedApplications := make(map[string]types.ApplicationDto)
	mappedCategories := make(map[string]dtos2.Category)
	for _, item := range applicationInfos {
		if _, ok := mappedApplications[item.ApiKey]; !ok {
			mappedApplications[item.ApiKey] = item
		}
	}
	for _, item := range categories {
		if _, ok := mappedCategories[item.Slug]; !ok {
			mappedCategories[item.Slug] = item
		}
	}

	mappedExistedPlatforms := make(map[string]bool)
	mappedExistedCategories := make(map[string]bool)
	mappedExistedTags := make(map[string]bool)

	if len(args.Platforms) > 0 {
		for _, item := range args.Platforms {
			if _, ok := mappedApplications[item]; ok {
				if _, exists := mappedExistedPlatforms[item]; !exists {
					platforms = append(platforms, item)
					mappedExistedPlatforms[item] = true
				}
			}
		}
		reelBaseInfo.Platforms = platforms
	}
	if len(args.Categories) > 0 {
		for _, item := range args.Categories {
			if _, ok := mappedCategories[item]; ok {
				if _, exists := mappedExistedCategories[item]; !exists {
					listCategory = append(listCategory, item)
					mappedExistedCategories[item] = true
				}
			}
		}
		reelBaseInfo.Categories = listCategory
	}
	if len(args.Tags) > 0 {
		for _, item := range args.Tags {
			if _, exists := mappedExistedTags[item]; !exists {
				tags = append(tags, strings.ReplaceAll(item, "#", ""))
				mappedExistedTags[item] = true
			}
		}
		reelBaseInfo.Tags = tags
	}

	if reelBaseInfo.ApprovingStatus == model.ReelApprovingStatusApproved {
		return nil, errors.New("you are not allowed to update approved reel")
	}

	if args.Thumbnail != "" {
		if strings.HasPrefix(args.Thumbnail, "data:image/") {
			thumbnailKey := fmt.Sprintf("playlist-thumbnail-%s-%d", reelID, time.Now().Unix())

			base64Data := args.Thumbnail

			fileExtension := ".jpg"
			if strings.Contains(args.Thumbnail, "image/png") {
				fileExtension = ".png"
			} else if strings.Contains(args.Thumbnail, "image/webp") {
				fileExtension = ".webp"
			}

			thumbnailKey += fileExtension

			imageDto := model.ImageDto{
				Key:    thumbnailKey,
				Base64: base64Data,
			}

			if !utils.ValidateBase64Size(args.Thumbnail, applicationInfo.MaxFileSize) {
				return &model.ReelResponse{}, fmt.Errorf("media size exceeds limit")
			}

			_, uploadResponse, err := r2.R2Service().UploadFileBase64(ctx, fmt.Sprintf("files-%s-%s", time.Now().String(), "media"), []model.ImageDto{imageDto})
			if err != nil {
				return nil, err
			}

			reelBaseInfo.Thumbnail = model.Media{
				URL:  uploadResponse[0].Url,
				Type: "image",
			}
		}
	}

	if args.Title != nil {
		if len(*args.Title) == 0 {
			return nil, fmt.Errorf("no tags specified")
		}
		reelBaseInfo.Title = *args.Title
	}

	if args.Description != nil {
		if len(*args.Description) == 0 {
			return nil, fmt.Errorf("no tags specified")
		}
		reelBaseInfo.Description = *args.Description
	}

	if args.Content != nil {
		if len(*args.Content) == 0 {
			return nil, fmt.Errorf("no tags specified")
		}
		reelBaseInfo.Content = *args.Content
	}

	if args.Tags != nil {
		if len(args.Tags) == 0 {
			return nil, fmt.Errorf("no tags specified")
		}
		tagsName := make([]string, len(args.Tags))
		for idx, tagName := range args.Tags {
			tagsName[idx] = fmt.Sprintf("#%s", tagName)
		}
		reelBaseInfo.Tags = tagsName
	}

	if args.IsAllowComment != nil {
		reelBaseInfo.IsAllowComment = *args.IsAllowComment
	}
	reelBaseInfo.UpdatedAt = time.Now()

	err = rhs.reelRepo.UpdatePendingReelForDashboard(ctx, reelID, reelBaseInfo)

	if err != nil {
		return reelResponse, err
	}

	reelResponse = &model.ReelResponse{
		ReelBaseInfo: reelBaseInfo,
	}

	return reelResponse, nil
}

func (rhs *reelHandlerServiceImpl) ApprovingReelStatus(ctx context.Context, userID string, args model.ApprovedReelStatusArgs) (*model.ReelBaseInfo, *model.ApprovedReelsBaseInfo, error) {
	var (
		wg               sync.WaitGroup
		tokenResp        *model.PeerTubeTokenResponse
		err              error
		pc               = httpclient.NewPeerTubeClient()
		newApproveRecord model.ApprovedReelsBaseInfo
	)

	wg.Add(1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in get admin token goroutine", "error", r)
				err = fmt.Errorf("panic in get admin token: %v", r)
			}
		}()
		defer wg.Done()
		tokenResp, err = pc.GetAdminToken(ctx)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, nil, err
	}

	reelBaseInfo, err := rhs.reelRepo.FindOnePendingByID(ctx, args.ReelID, &bson.M{"approving_status": model.ReelApprovingStatusPending, "type": model.PostReelType})
	if err != nil {
		return nil, nil, err
	}

	if reelBaseInfo.ApprovingStatus == model.ReelApprovingStatusApproved {
		return nil, nil, fmt.Errorf("reel %s is already update %s ApprovingReelStatus", args.ReelID, reelBaseInfo.ApprovingStatus)
	}

	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user token: %w", err)
	}

	if args.ApprovingStatus == model.ReelApprovingStatusApproved {
		if err := rhs.peerTubeService.UpdateVideoStatusInPeerTube(
			ctx,
			args.ReelID,
			model.PTPublic,
			tokenResp.AccessToken,
		); err != nil {
			slog.Error("failed to update PeerTube status to public",
				"reel_id", args.ReelID,
				"error", err)
		}
	} else {
		if err := rhs.peerTubeService.UpdateVideoStatusInPeerTube(
			ctx,
			args.ReelID,
			model.PTPrivate,
			tokenResp.AccessToken,
		); err != nil {
			slog.Error("failed to update PeerTube status to private",
				"reel_id", args.ReelID,
				"error", err)
		}
	}

	approvedReelStatusArgs := model.ApprovedReelsBaseInfo{
		ReelID:          args.ReelID,
		ApprovingStatus: args.ApprovingStatus,
		ApprovedBy:      userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		ID:              bson.NewObjectID(),
	}

	wg.Add(2)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in new approved reel record (approval) goroutine", "error", r)
				err = fmt.Errorf("panic in new approved reel record (approval): %v", r)
			}
		}()
		defer wg.Done()
		newApproveRecord, err = rhs.reelRepo.NewApprovedReelRecord(ctx, approvedReelStatusArgs)
		if err != nil {
			return
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered from panic in update reel approving status goroutine", "error", r)
				err = fmt.Errorf("panic in update reel approving status: %v", r)
			}
		}()
		defer wg.Done()
		err = rhs.reelRepo.UpdateReelApprovingStatus(ctx, args.ReelID, args.ApprovingStatus)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, nil, err
	}

	reelBaseInfo.ApprovingStatus = args.ApprovingStatus

	return &reelBaseInfo, &newApproveRecord, nil
}

func (rhs *reelHandlerServiceImpl) GetApiKeyFromReelTags(apps []types.ApplicationDto, tags []string) []string {
	mappedApplication := make(map[string]bool, len(apps))
	mappedApiKeys := make(map[string]bool)
	var apiKeys []string
	for _, appInfo := range apps {
		if _, ok := mappedApplication[appInfo.ApiKey]; !ok {
			mappedApplication[appInfo.ApiKey] = true
		}
	}
	for _, reelTag := range tags {
		correctlyApiKey := strings.ReplaceAll(reelTag, "#", "")
		if _, isAdded := mappedApiKeys[correctlyApiKey]; !isAdded {
			if _, ok := mappedApplication[correctlyApiKey]; ok {
				apiKeys = append(apiKeys, correctlyApiKey)
			}
			mappedApiKeys[correctlyApiKey] = true
		}
	}

	return apiKeys
}

func (rhs *reelHandlerServiceImpl) ApprovingReelStatusWithNotify(ctx context.Context, userID string, args model.ApprovedReelStatusArgs, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelBaseInfo, error) {
	_, reelApprove, err := rhs.ApprovingReelStatus(ctx, userID, args)
	if err != nil {
		return nil, err
	}
	reelBaseInfo, err := rhs.reelRepo.FindOneByID(ctx, args.ReelID, &bson.M{})
	if err != nil {
		return nil, err
	}

	if err := reels.ReelNotificationService().SendApprovedReelNotification(ctx, &reelBaseInfo, apiKey, *reelApprove, userInfo); err != nil {
		global.Logger.Error("Failed to send comment notifications", zap.Error(err))
	}

	reelBaseInfo.ApprovingStatus = args.ApprovingStatus

	return &reelBaseInfo, nil
}

func (rhs *reelHandlerServiceImpl) DeleteReelForAdmin(ctx context.Context, reelID string, userID string, key string) error {
	if err := rhs.peerTubeService.DeleteVideoFromPeerTube(ctx, reelID); err != nil {
		slog.Error("failed to delete PeerTube video for admin",
			"reel_id", reelID,
			"user_id", userID,
			"error", err)
		return fmt.Errorf("failed to delete PeerTube video: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) DeleteReel(ctx context.Context, reelID string, userID string, key string) error {
	if err := rhs.peerTubeService.DeleteVideoFromPeerTube(ctx, reelID); err != nil {
		slog.Error("failed to delete PeerTube video",
			"reel_id", reelID,
			"user_id", userID,
			"error", err)
		return fmt.Errorf("failed to delete PeerTube video: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) BuildPeerTubeUpdateRequest(args model.UpdateReelArgs) model.PeerTubeVideoUpdateRequest {
	updateReq := model.PeerTubeVideoUpdateRequest{}

	if args.Title != nil {
		updateReq.Name = *args.Title
	}

	if args.Description != nil {
		updateReq.Description = *args.Content
	}

	if args.Content != nil {
		updateReq.Support = *args.Description
	}

	if args.Tags != nil {
		updateReq.Tags = args.Tags
	}

	if args.IsAllowComment != nil {
		commentsPolicy := 0
		if *args.IsAllowComment {
			commentsPolicy = 1
		}
		updateReq.CommentsPolicy = &commentsPolicy
	}

	if args.Thumbnail.StrBase64 != "" {
		updateReq.ThumbnailFile = args.Thumbnail
	}

	return updateReq
}

func (rhs *reelHandlerServiceImpl) CreateReelCommentInPeerTube(ctx context.Context, reelID string, req *model.CreateReelCommentRequest, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.PeerTubeComment, error) {
	var (
		ptComment    *model.PeerTubeComment
		reelBaseInfo *model.ReelResponse
		err          error
	)

	reelBaseInfo, err = reels.ReelInfoService().GetReelByID(ctx, reelID, userID, apiKey, userInfo)
	if err != nil {
		return nil, err
	}

	if reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusApproved && reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusPublished {
		return nil, fmt.Errorf("reel is not approved")
	}

	userMapping, err := peertube.PeerTubeService().GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	ptClient := httpclient.NewPeerTubeClient()
	tokenResp, err := ptClient.GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userInfo.Sub.String())
	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	createReq := model.CreatePeerTubeCommentRequest{
		Text:        req.Content,
		InReplyToID: req.ReplyToCommentID,
	}

	ptComment, err = ptClient.CreateComment(ctx, *reelBaseInfo.PeerTubeVideoUUID, createReq, tokenResp.AccessToken)
	logEntry := model.Log{}
	if err != nil {
		errStr := err.Error()
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionApproveReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
	} else {
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionApproveReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusSuccess, nil)
	}

	if err == nil {
		if _, err = rhs.reelRepo.IncReelBaseStats(ctx, reelID, bson.M{"total_comments": 1}); err != nil {
			global.Logger.Error("failed to update reel stats", zap.String("reel_id", reelID), zap.Error(err))
			errStr := err.Error()
			logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionApproveReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
		}

		if err == nil {
			if err = reels.ReelNotificationService().SendCommentNotifications(ctx, ptComment, reelBaseInfo, apiKey, userID); err != nil {
				global.Logger.Error("Failed to send comment notifications", zap.Error(err))
				errStr := err.Error()
				logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionApproveReel, &reelBaseInfo.ReelBaseInfo, model.LogStatusFailed, &errStr)
			}
		}
	}

	//logEntry.After.(map[string]interface{})["reply_to_id"] = req.ReplyToCommentID
	logEntry.After.(map[string]interface{})["comment"] = ptComment

	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
	}
	return ptComment, nil
}

func (rhs *reelHandlerServiceImpl) DeleteReelComment(ctx context.Context, reelID string, commentID int, userID string, apiKey string, userInfo model.JwtPayloadKc) error {
	userMapping, err := peertube.PeerTubeService().GetOrCreatePeerTubeUser(ctx, userInfo)
	if err != nil {
		return err
	}

	reelBaseInfo, err := rhs.reelRepo.FindOneByID(ctx, reelID, &bson.M{})
	if err != nil {
		return err
	}

	ptClient := httpclient.NewPeerTubeClient()
	userName := strings.Split(userMapping.PeerTubeUsername, "@")[0]
	tokenResp, err := ptClient.GetUserToken(ctx, userName, userMapping.PeerTubePassword, userInfo.Sub.String())
	if err != nil {
		return fmt.Errorf("failed to get PeerTube token: %w", err)
	}

	// Validate ownership: only the commenter can delete their comment.
	var (
		found             bool
		targetCommenter   string
		currentCursor     *string
		listCommentsLimit = 50
	)
	for {
		commentsResp, err := reels.ReelInfoService().ListCommentsByReelID(ctx, reelID, listCommentsLimit, currentCursor, apiKey, &userInfo)
		if err != nil {
			return err
		}
		for _, c := range commentsResp.Comments {
			if c.ID == commentID {
				targetCommenter = c.CommenterID
				found = true
				break
			}
			for _, r := range c.Replies {
				if r.ID == commentID {
					targetCommenter = r.CommenterID
					found = true
					break
				}
			}
			if found {
				break
			}
		}

		if found || !commentsResp.HasNext {
			break
		}
		currentCursor = &commentsResp.NextCursor
	}

	if !found {
		return fmt.Errorf("comment not found")
	}
	if targetCommenter != userID {
		return fmt.Errorf("forbidden")
	}

	logEntry := model.Log{}

	if err = ptClient.DeleteComment(ctx, *reelBaseInfo.PeerTubeVideoUUID, commentID, tokenResp.AccessToken); err != nil {
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionDeleteComment, &reelBaseInfo, model.LogStatusFailed, nil)
	} else {
		logEntry = utils.CreateLogEntryFromReel(userInfo, model.LogActionDeleteComment, &reelBaseInfo, model.LogStatusSuccess, nil)
	}
	logEntry.Before.(map[string]interface{})["comment_id"] = commentID
	logEntry.After.(map[string]interface{})["comment_id"] = commentID

	if err == nil {
		if _, err = rhs.reelRepo.IncReelBaseStats(ctx, reelID, bson.M{"total_comments": -1}); err != nil {
			global.Logger.Error("failed to update reel stats", zap.String("reel_id", reelID), zap.Error(err))
			logEntry.Status = model.LogStatusFailed
			errStr := err.Error()
			logEntry.Reason = &errStr
		}
	}

	if err = logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) MergeReelPlatformsByIDs(ctx context.Context, reelIDs []string, platforms []string) error {
	err := rhs.reelRepo.UpdateReelPlatformsByIDs(ctx, reelIDs, platforms)
	return err
}

func (rhs *reelHandlerServiceImpl) validateMediaURLs(media []string, thumbnail string) error {
	for _, mediaURL := range media {
		if !utils.IsImageURL(mediaURL) {
			return fmt.Errorf("article media must be image URLs, invalid URL: %s", mediaURL)
		}
	}

	if thumbnail != "" && !utils.IsImageURL(thumbnail) {
		return fmt.Errorf("thumbnail must be an image URL")
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) validateSound(sound string, maxFileSize int) error {
	if sound == "" {
		return nil
	}

	if !utils.ValidateBase64Size(sound, maxFileSize) {
		return fmt.Errorf("sound size exceeds limit")
	}

	if _, err := utils.ValidateBase64Audio(sound); err != nil {
		return fmt.Errorf("invalid sound file: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) buildArticleBaseInfo(userID string, args model.CreateArticleForUserArgs, tags []string) model.ReelBaseInfo {
	isInternalOwner := DefaultInternalOwnerValue

	return model.ReelBaseInfo{
		OwnerID:            userID,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Title:              args.Title,
		Type:               model.PostArticleType,
		Description:        args.Description,
		Content:            args.Content,
		Tags:               tags,
		Status:             args.Status,
		Participants:       []string{},
		IsAllowComment:     args.IsAllowComment,
		ScheduledAt:        args.ScheduledAt,
		NotificationStatus: model.NotificationSendStatusSent,
		IsInternalOwner:    &isInternalOwner,
		ID:                 uuid.NewString(),
		ApprovingStatus:    model.ReelApprovingStatusPending,
	}
}

func (rhs *reelHandlerServiceImpl) buildMediaItems(mediaURLs []string) ([]model.Media, error) {
	mediaItems := make([]model.Media, 0, len(mediaURLs))

	for _, mediaURL := range mediaURLs {
		mediaItems = append(mediaItems, model.Media{
			URL:  mediaURL,
			Type: MediaTypeImage,
		})
	}

	return mediaItems, nil
}

func (rhs *reelHandlerServiceImpl) createReelLogEntry(ctx context.Context, owner model.JwtPayloadKc, reelBaseInfo model.ReelBaseInfo) error {
	logEntry := utils.CreateLogEntryFromReel(owner, model.LogActionCreateReel, &reelBaseInfo, model.LogStatusSuccess, nil)

	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (rhs *reelHandlerServiceImpl) processTagsForReel(inputTags []string, applicationInfos []*types.ApplicationDto, categories []dtos2.Category) ([]string, error) {
	tagMap := make(map[string]bool)

	for _, tag := range inputTags {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			tagLower := strings.ToLower(tag)
			if !tagMap[tagLower] {
				tagMap[tagLower] = true
			}
		}
	}

	for _, appInfo := range applicationInfos {
		reelTag := fmt.Sprintf("#%s", appInfo.Slug)
		tagLower := strings.ToLower(reelTag)
		if !tagMap[tagLower] {
			tagMap[tagLower] = true
		}
	}

	tags := make([]string, 0, len(tagMap))
	for tag := range tagMap {
		tags = append(tags, tag)
		if len(tags) >= MaxTags {
			break
		}
	}

	return tags, nil
}

func (rhs *reelHandlerServiceImpl) buildPlatformsList(applicationInfos []*types.ApplicationDto) []string {
	platforms := make([]string, 0, len(applicationInfos))
	for _, appInfo := range applicationInfos {
		platforms = append(platforms, strings.ToLower(appInfo.ApiKey))
	}
	return platforms
}

func (rhs *reelHandlerServiceImpl) buildCategoriesList(requestedCategories []string, availableCategories []dtos2.Category) []string {
	if len(requestedCategories) == 0 {
		return []string{}
	}

	categoryMap := make(map[string]string)
	for _, categoryInfo := range availableCategories {
		categoryMap[strings.ToLower(categoryInfo.Slug)] = categoryInfo.Slug
	}

	listCategories := make([]string, 0, len(requestedCategories))
	for _, categorySlug := range requestedCategories {
		if _, ok := categoryMap[strings.ToLower(categorySlug)]; ok {
			listCategories = append(listCategories, strings.ToLower(categorySlug))
		}
	}

	return listCategories
}

func (rhs *reelHandlerServiceImpl) buildReelBaseInfoForDashboard(userID string, args model.CreateReelForDashboardArgs, reelType model.PostTypes, tags []string, platforms []string, categories []string) model.ReelBaseInfo {
	isInternalOwner := DefaultInternalOwnerValue

	return model.ReelBaseInfo{
		ID:                 uuid.NewString(),
		OwnerID:            userID,
		Platforms:          platforms,
		CreatedAt:          time.Now(),
		Categories:         categories,
		UpdatedAt:          time.Now(),
		Title:              args.Title,
		Playlist:           args.Playlist,
		Type:               reelType,
		Description:        args.Description,
		Content:            args.Content,
		Tags:               tags,
		Status:             model.Private,
		Participants:       []string{},
		IsAllowComment:     args.IsAllowComment,
		ScheduledAt:        args.ScheduledAt,
		NotificationStatus: model.NotificationSendStatusSent,
		IsInternalOwner:    &isInternalOwner,
		ApprovingStatus:    model.ReelApprovingStatusPending,
	}
}

func (rhs *reelHandlerServiceImpl) buildPeerTubeImportRequest(args model.CreateReelForDashboardArgs, tags []string, ownerMapping *model.PeerTubeUserMapping) model.PeerTubeImportRequest {
	return model.PeerTubeImportRequest{
		TargetURL:       args.Media[0],
		ChannelID:       ownerMapping.PeerTubeChannelIDs[0],
		Name:            args.Title,
		Privacy:         int(model.PTPublic),
		NSFW:            false,
		Tags:            tags,
		WaitTranscoding: true,
	}
}
