package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/cronjob"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/logs"
	"ecom/internal/service/peertube"
	"ecom/internal/service/r2"
	"ecom/internal/service/r2/dtos"
	"ecom/internal/service/reels"
	"ecom/internal/utils"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

type reelScheduleServiceImpl struct {
	reelRepo    repo.IReelRepository
	cronService cronjob.ICronjobService
	peertube    peertube.IPeerTubeService
}

func NewReelScheduleServiceImpl(reelRepo repo.IReelRepository, cronService cronjob.ICronjobService, peertube peertube.IPeerTubeService) reels.IReelScheduleService {
	service := &reelScheduleServiceImpl{
		reelRepo:    reelRepo,
		cronService: cronService,
		peertube:    peertube,
	}
	return service
}

func (s *reelScheduleServiceImpl) CreateSchedule(ctx context.Context, userID string, args model.CreateReelScheduleArgs) (*model.ReelBaseInfo, *model.ReelSchedule, error) {
	reelBaseInfo, err := s.reelRepo.FindOnePendingByID(ctx, args.ReelID, &bson.M{"approving_status": model.ReelApprovingStatusApproved, "status": model.Private, "owner_id": userID})
	if err != nil {
		return nil, nil, err
	}
	if reelBaseInfo.ID == "" || reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusApproved {
		return nil, nil, fmt.Errorf("make sure reel is approved")
	}
	schedule := model.ReelSchedule{
		ReelID:      args.ReelID,
		Type:        reelBaseInfo.Type,
		ScheduledAt: args.ScheduledAt,
		Status:      model.ReelScheduleStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		CreatedBy:   userID,
	}

	result, err := s.reelRepo.CreateReelSchedule(ctx, schedule)
	if err != nil {
		return nil, nil, err
	}
	return &reelBaseInfo, &result, nil
}

func (s *reelScheduleServiceImpl) CreateSchedulesBatch(ctx context.Context, userInfo model.JwtPayloadKc, args model.CreateReelSchedulesBatchArgs) (*model.CreateReelSchedulesBatchResponse, error) {
	response := &model.CreateReelSchedulesBatchResponse{
		Successful: []model.ReelSchedule{},
		Failed:     []model.BatchScheduleError{},
		Total:      len(args.Schedules),
	}
	before := make(map[string]interface{})
	after := make(map[string]interface{})

	for _, scheduleItem := range args.Schedules {
		reelBaseInfo, err := s.reelRepo.FindOnePendingByID(ctx, scheduleItem.ReelID, &bson.M{"approving_status": model.ReelApprovingStatusApproved, "status": model.Private, "owner_id": userInfo.Sub.String()})
		if err != nil {
			return nil, err
		}
		if reelBaseInfo.ID == "" || reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusApproved {
			return nil, fmt.Errorf("make sure reel is approved")
		}

		if scheduleItem.ScheduledAt.Before(time.Now()) {
			response.Failed = append(response.Failed, model.BatchScheduleError{
				ReelID:      scheduleItem.ReelID,
				ScheduledAt: scheduleItem.ScheduledAt.Format(time.RFC3339),
				Error:       "Scheduled time must be in the future",
			})
			continue
		}

		schedule := model.ReelSchedule{
			Type:        reelBaseInfo.Type,
			ReelID:      scheduleItem.ReelID,
			ScheduledAt: scheduleItem.ScheduledAt,
			Status:      model.ReelScheduleStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			CreatedBy:   userInfo.Sub.String(),
		}

		result, err := s.reelRepo.CreateReelSchedule(ctx, schedule)
		logEntry := model.Log{}
		if err != nil {
			response.Failed = append(response.Failed, model.BatchScheduleError{
				ReelID:      scheduleItem.ReelID,
				ScheduledAt: scheduleItem.ScheduledAt.Format(time.RFC3339),
				Error:       err.Error(),
			})
			errStr := err.Error()
			logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: userInfo.Sub}, model.LogActionCreateReelSchedulesBatch, &reelBaseInfo, model.LogStatusFailed, &errStr)
		} else {
			response.Successful = append(response.Successful, result)
			logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: userInfo.Sub}, model.LogActionCreateReelSchedulesBatch, &reelBaseInfo, model.LogStatusSuccess, nil)
		}

		logEntry.After.(map[string]interface{})["scheduled_id"] = schedule.ID.Hex()
		logEntry.After.(map[string]interface{})["scheduled_at"] = schedule.ScheduledAt
		logEntry.After.(map[string]interface{})["approving_status"] = model.ReelApprovingStatusScheduled

		if _, ok := before["items"]; !ok {
			before["items"] = []interface{}{logEntry.Before}
		} else {
			before["items"] = append(before["items"].([]interface{}), logEntry.Before)
		}

		if _, ok := after["items"]; !ok {
			after["items"] = []interface{}{logEntry.After}
		} else {
			after["items"] = append(after["items"].([]interface{}), logEntry.After)
		}
	}

	response.SuccessCount = len(response.Successful)
	response.FailureCount = len(response.Failed)

	if err := logs.LogService().CreateLog(ctx, model.Log{
		Before: before,
		After:  after,
		Action: model.LogActionCreateReelSchedulesBatch,
		Status: model.LogStatusSuccess,
		Email:  userInfo.Email,
		Who:    userInfo.Sub.String(),
	}); err != nil {
		global.Logger.Error("Failed to create log entry for approve reels batch", zap.Error(err))
	}

	return response, nil
}

func (s *reelScheduleServiceImpl) CreateReelImportsBatch(ctx context.Context, userID string, args model.CreateReelImportsBatchArgs) (*model.CreateReelImportsBatchResponse, error) {
	response := &model.CreateReelImportsBatchResponse{
		Successful: []model.ReelSchedule{},
		Failed:     []model.BatchImportError{},
		Total:      len(args.Imports),
	}

	for _, importItem := range args.Imports {
		if importItem.ScheduledAt.Before(time.Now()) {
			response.Failed = append(response.Failed, model.BatchImportError{
				Title:       importItem.Title,
				ScheduledAt: importItem.ScheduledAt.Format(time.RFC3339),
				Error:       "Scheduled time must be in the future",
			})
			continue
		}

		if importItem.Status == "" {
			importItem.Status = model.Published
		}

		importSchedule := model.ReelImportSchedule{
			Title:          importItem.Title,
			Description:    importItem.Description,
			Media:          importItem.MediaURL,
			Thumbnail:      importItem.ThumbnailURL,
			Tags:           importItem.Tags,
			ScheduledAt:    importItem.ScheduledAt,
			IsAllowComment: importItem.IsAllowComment,
			Status:         importItem.Status,
			Content:        importItem.Content,
		}

		result, err := s.reelRepo.CreateReelSchedule(ctx, model.ReelSchedule{
			ScheduledAt: importItem.ScheduledAt,
			Status:      model.ReelScheduleStatusPendingImport,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			CreatedBy:   userID,
			Metadata:    &importSchedule,
		})
		if err != nil {
			response.Failed = append(response.Failed, model.BatchImportError{
				Title:       importItem.Title,
				ScheduledAt: importItem.ScheduledAt.Format(time.RFC3339),
				Error:       fmt.Sprintf("Failed to save import schedule: %s", err.Error()),
			})
			continue
		}

		response.Successful = append(response.Successful, result)
	}

	response.SuccessCount = len(response.Successful)
	response.FailureCount = len(response.Failed)

	return response, nil
}

func (s *reelScheduleServiceImpl) UpdateSchedule(ctx context.Context, userID string, scheduleID string, args model.UpdateReelScheduleArgs) (*model.ReelSchedule, error) {
	objID, err := bson.ObjectIDFromHex(scheduleID)
	if err != nil {
		return nil, err
	}

	update := bson.M{
		"updated_at": time.Now(),
	}
	if args.ScheduledAt != nil {
		update["scheduled_at"] = *args.ScheduledAt
	}
	if args.Status != nil {
		update["status"] = *args.Status
	}

	err = s.reelRepo.UpdateReelSchedule(ctx, objID, update)
	if err != nil {
		return nil, err
	}

	result, err := s.reelRepo.FindReelScheduleByID(ctx, objID)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *reelScheduleServiceImpl) DeleteSchedule(ctx context.Context, userID string, scheduleID string) error {
	objID, err := bson.ObjectIDFromHex(scheduleID)
	if err != nil {
		return err
	}
	return s.reelRepo.DeleteReelSchedule(ctx, objID)
}

func (s *reelScheduleServiceImpl) ListSchedules(ctx context.Context, params model.ReelSchedulePaginationParams) (*model.ReelSchedulePaginationResponse, error) {
	filter := bson.M{}
	if params.Status != nil {
		filter["status"] = *params.Status
	}
	if params.ReelID != nil {
		filter["reel_id"] = *params.ReelID
	}

	total, err := s.reelRepo.CountReelSchedules(ctx, filter)
	if err != nil {
		return nil, err
	}

	page := 1
	if params.Page != nil {
		page = *params.Page
	}
	pageSize := 10
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	skip := (page - 1) * pageSize
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	schedules, err := s.reelRepo.FindReelSchedules(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.ReelSchedulePaginationResponse{
		Schedules: schedules,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: totalPages,
	}, nil
}

func (s *reelScheduleServiceImpl) GetScheduleDetail(ctx context.Context, scheduleID string) (*model.ReelSchedule, error) {
	objID, err := bson.ObjectIDFromHex(scheduleID)
	if err != nil {
		return nil, err
	}
	result, err := s.reelRepo.FindReelScheduleByID(ctx, objID)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *reelScheduleServiceImpl) StartScheduleCronjob() error {
	s.cronService.AddInterval("reel_schedule_cronjob", 30*1000, func() {
		ctx := context.Background()
		if err := s.processDueSchedules(ctx); err != nil {
			global.Logger.Error("Failed to process due reel schedules", zap.Error(err))
		}
	})
	return nil
}

func (s *reelScheduleServiceImpl) processDueSchedules(ctx context.Context) error {
	var (
		wg              sync.WaitGroup
		err             error
		schedules       []model.ReelSchedule
		importSchedules []model.ReelSchedule
	)

	filter := bson.M{
		"status":       model.ReelScheduleStatusPending,
		"scheduled_at": bson.M{"$lte": time.Now()},
	}
	importFilter := bson.M{
		"status":       model.ReelScheduleStatusPendingImport,
		"scheduled_at": bson.M{"$lte": time.Now()},
		"type":         model.PostReelType,
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		schedules, err = s.reelRepo.FindReelSchedules(ctx, filter, options.Find().SetLimit(50)) // Record item as a pending reel in reels collection
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		importSchedules, err = s.reelRepo.FindReelSchedules(ctx, importFilter, options.Find().SetLimit(50)) // Just storage the metadata of import schedule in reel_schedules collection
		if err != nil {
			return
		}
	}()
	wg.Wait()

	// Upload media, files and publish to peerTube
	for _, schedule := range schedules {
		var err error
		switch schedule.Type {
		case model.PostArticleType:
			err = s.publishArticle(ctx, schedule)
			break
		case model.PostReelType:
			err = s.publishReel(ctx, schedule)
			break
		default:
			break
		}

		if err != nil {
			global.Logger.Error("Failed to publish reel from schedule", zap.String("schedule_id", schedule.ID.Hex()), zap.Error(err))
			s.reelRepo.UpdateReelSchedule(ctx, schedule.ID, bson.M{
				"status":     model.ReelScheduleStatusFailed,
				"updated_at": time.Now(),
			})
			continue
		}

		s.reelRepo.UpdateReelSchedule(ctx, schedule.ID, bson.M{
			"status":     model.ReelScheduleStatusPublished,
			"updated_at": time.Now(),
		})
	}

	// Import media, files and published to peerTube and create reel record in reels collection
	for _, importSchedule := range importSchedules {
		err = s.importFromSchedule(ctx, importSchedule)
		if err != nil {
			fmt.Println(err, "importFromSchedule")
		}
	}

	return nil
}

func (s *reelScheduleServiceImpl) importFromSchedule(ctx context.Context, importSchedule model.ReelSchedule) error {
	userMapping, err := s.peertube.GetPeerTubeUserMapping(ctx, importSchedule.CreatedBy)
	if err != nil {
		return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
	}

	userToken, err := httpclient.NewPeerTubeClient().GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
	if err != nil {
		return fmt.Errorf("failed to get admin token: %w", err)
	}

	importReq := model.PeerTubeImportRequest{
		TargetURL: importSchedule.Metadata.Media,
		ChannelID: userMapping.PeerTubeChannelIDs[0],
		Name:      importSchedule.Metadata.Title,
		Privacy:   int(model.PTPublic),
		NSFW:      false,
	}

	importResp, err := reels.ReelHandlerService().ImportVideoWithTokenRetry(ctx, importReq, userToken, httpclient.NewPeerTubeClient())
	if err != nil {
		global.Logger.Error("Failed to import video", zap.Error(err),
			zap.String("schedule_id", importSchedule.ID.Hex()),
			zap.String("user_id", importSchedule.CreatedBy),
		)
		return nil
	}
	importSchedule.Metadata.ShortUUID = importResp.Video.ShortUUID
	importSchedule.Metadata.VideoUUID = importResp.Video.UUID
	importSchedule.Status = model.ReelScheduleStatusImported

	if err := s.CreateReelFromImport(ctx, importSchedule, userToken.AccessToken); err != nil {
		global.Logger.Error("Failed to create reel from import schedule", zap.String("schedule_id", importSchedule.ID.Hex()), zap.Error(err))
		s.reelRepo.UpdateReelImportSchedule(ctx, importSchedule.ID, bson.M{
			"status":     "failed",
			"updated_at": time.Now(),
		})
		return nil
	}

	s.reelRepo.UpdateReelImportSchedule(ctx, importSchedule.ID, bson.M{
		"status":     "published",
		"updated_at": time.Now(),
	})

	return nil
}

func (s *reelScheduleServiceImpl) publishArticle(ctx context.Context, schedule model.ReelSchedule) error {
	reelBaseInfo, err := s.reelRepo.FindOnePendingByID(ctx, schedule.ReelID, &bson.M{"type": model.PostArticleType, "status": model.Private})
	if err != nil {
		global.Logger.Error("Failed to update PeerTube video privacy", zap.Error(err))
	} else {
		_, appInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, reelBaseInfo.Platforms[0])

		userMapping, err := s.peertube.GetPeerTubeUserMapping(ctx, schedule.CreatedBy)
		if err != nil {
			return fmt.Errorf("failed to get PeerTube user mapping: %w", err)
		}

		userToken, err := httpclient.NewPeerTubeClient().GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword, userMapping.UserID)
		if err != nil {
			return fmt.Errorf("failed to get admin token: %w", err)
		}

		importReq := model.PeerTubeImportRequest{
			TargetURL: *appInfo.DefaultMedia,
			ChannelID: userMapping.PeerTubeChannelIDs[0],
			Name:      schedule.Metadata.Title,
			Privacy:   int(model.PTPublic),
			NSFW:      false,
		}
		importResp, err := reels.ReelHandlerService().ImportVideoWithTokenRetry(ctx, importReq, userToken, httpclient.NewPeerTubeClient())
		if err != nil {
			global.Logger.Error("Failed to import video", zap.Error(err))
			return nil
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
				return err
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

		if reelBaseInfo.Thumbnail.URL != "" && utils.IsImageURL(reelBaseInfo.Thumbnail.URL) {
			var thumbArgs []dtos.R2UploadFromURLDto
			thumbArgs = append(thumbArgs, dtos.R2UploadFromURLDto{
				URL:  reelBaseInfo.Thumbnail.URL,
				Name: fmt.Sprintf("article_thumbnail_%s_%s", reelBaseInfo.Title, strings.ReplaceAll(time.Now().String(), " ", "")),
			})
			_, uploadThumbnailResponse, err := r2.R2Service().UploadFromURL(ctx, fmt.Sprintf("articles-%s", strings.ReplaceAll(time.Now().String(), " ", "")), thumbArgs)
			if err != nil {
				global.Logger.Error("Failed to upload article thumbnail to R2", zap.Error(err))
				return err
			}
			if len(uploadThumbnailResponse) > 0 {
				reelBaseInfo.Thumbnail.URL = uploadThumbnailResponse[0].Url
				reelBaseInfo.Thumbnail.Type = "image"
			}
		} else {
			reelBaseInfo.Thumbnail.URL = reelBaseInfo.Media[0].URL
			reelBaseInfo.Thumbnail.Type = reelBaseInfo.Media[0].Type
		}

		reelBaseInfo.Status = model.Published
		reelBaseInfo.UpdatedAt = time.Now()
		reelBaseInfo.ScheduledAt = &schedule.ScheduledAt
		vidID := importResp.Video.UUID
		reelBaseInfo.PeerTubeVideoUUID = &vidID

		err = s.reelRepo.UpdateReelByID(ctx, schedule.ReelID, reelBaseInfo)
		logEntry := model.Log{}
		if err != nil {
			errStr := err.Error()
			logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: uuid.MustParse(schedule.CreatedBy)}, model.LogActionApproveReel, &reelBaseInfo, model.LogStatusFailed, &errStr)
		} else {
			logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: uuid.MustParse(schedule.CreatedBy)}, model.LogActionApproveReel, &reelBaseInfo, model.LogStatusSuccess, nil)
		}

		logEntry.Before.(map[string]interface{})["scheduled_id"] = schedule.ID.Hex()
		logEntry.Before.(map[string]interface{})["approving_status"] = model.ReelApprovingStatusScheduled
		logEntry.After.(map[string]interface{})["approving_status"] = model.ReelApprovingStatusApproved
		logEntry.After.(map[string]interface{})["scheduled_id"] = schedule.ID.Hex()
		logEntry.After.(map[string]interface{})["published_at"] = time.Now()

		if err = logs.LogService().CreateLog(ctx, logEntry); err != nil {
			global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
		}
	}

	return err
}

func (s *reelScheduleServiceImpl) publishReel(ctx context.Context, schedule model.ReelSchedule) error {
	reel, err := s.reelRepo.FindOnePendingByID(ctx, schedule.ReelID, &bson.M{})
	if err == nil && reel.ID != "" && reel.Status == model.Private && reel.ApprovingStatus == model.ReelApprovingStatusApproved {
		_, err = reels.ReelHandlerService().PublishedReelForDashboard(ctx, reel.ID)
		if err != nil {
			global.Logger.Error("Failed to publish reel for dashboard", zap.Error(err))
		}
		pc := httpclient.NewPeerTubeClient()
		adminToken, err := pc.GetAdminToken(ctx)
		if err != nil {
			global.Logger.Error("Failed to get admin token to publish reel", zap.Error(err))
		}
		return s.peertube.UpdateVideoStatusInPeerTube(ctx, *reel.PeerTubeVideoUUID, model.PTPublic, adminToken.AccessToken)
	}

	return nil
}

func (s *reelScheduleServiceImpl) CreateReelFromImport(ctx context.Context, importSchedule model.ReelSchedule, token string) error {
	reelImport := *importSchedule.Metadata
	parseUUID := importSchedule.Metadata.VideoUUID
	reel := model.ReelBaseInfo{
		ID:                 uuid.NewString(),
		PeerTubeVideoUUID:  &parseUUID,
		Title:              reelImport.Title,
		Description:        reelImport.Description,
		Tags:               reelImport.Tags,
		OwnerID:            importSchedule.CreatedBy,
		IsAllowComment:     reelImport.IsAllowComment,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Status:             model.Published,
		ApprovingStatus:    model.ReelApprovingStatusApproved,
		NotificationStatus: model.NotificationSendStatusSent,
		Type:               model.PostReelType,
		ScheduledAt:        &importSchedule.ScheduledAt,
	}

	videoDetails, err := s.peertube.WaitForVideoReady(ctx, importSchedule.Metadata.VideoUUID, token)

	if err != nil {
		return fmt.Errorf("failed to wait for video ready in CreateReelFromImport: %w", err)
	}

	reel.Media = []model.Media{
		{
			URL:         videoDetails.PlaylistURL,
			Type:        "video",
			Duration:    &videoDetails.Duration,
			Poster:      fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.PreviewPath),
			DownloadURL: videoDetails.StreamingPlaylists[0].Files[0].FileDownloadURL,
		},
	}
	reel.Thumbnail = model.Media{
		URL:  fmt.Sprintf("%s%s", global.Config.PeerTube.BaseURL, videoDetails.ThumbnailPath),
		Type: "image",
	}

	_, err = s.reelRepo.CreateReelBaseInfo(ctx, reel)
	if err != nil {
		return fmt.Errorf("failed to create reel base info: %w", err)
	}

	logEntry := model.Log{
		Who:    importSchedule.CreatedBy,
		Action: model.LogActionCreateReelFromImport,
		Before: map[string]interface{}{
			"schedule_id": importSchedule.ID.Hex(),
			"title":       videoDetails.Name,
			"video_uuid":  reelImport.VideoUUID,
			"status":      model.ReelScheduleStatusImported,
		},
		After: map[string]interface{}{
			"schedule_id":  importSchedule.ID.Hex(),
			"title":        videoDetails.Name,
			"reel_id":      importSchedule.ReelID,
			"video_uuid":   reelImport.VideoUUID,
			"status":       model.ReelScheduleStatusPublished,
			"published_at": time.Now(),
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for create reel from import", zap.Error(err))
	}

	return nil
}
