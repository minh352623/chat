package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/cronjob"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/logs"
	"ecom/internal/service/peertube"
	"ecom/internal/service/reels"
	"fmt"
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

func (s *reelScheduleServiceImpl) CreateSchedule(ctx context.Context, userID string, args model.CreateReelScheduleArgs) (*model.ReelSchedule, error) {
	reelBaseInfo, err := s.reelRepo.GetReelResponseFromDB(ctx, args.ReelID, &userID, "", nil)
	if err != nil {
		return nil, err
	}
	if reelBaseInfo == nil || reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusApproved {
		return nil, fmt.Errorf("make sure reel is approved")
	}
	schedule := model.ReelSchedule{
		ID:          bson.NewObjectID(),
		ReelID:      args.ReelID,
		ScheduledAt: args.ScheduledAt,
		Status:      model.ReelScheduleStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		CreatedBy:   userID,
	}

	result, err := s.reelRepo.CreateReelSchedule(ctx, schedule)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *reelScheduleServiceImpl) CreateSchedulesBatch(ctx context.Context, userID string, args model.CreateReelSchedulesBatchArgs) (*model.CreateReelSchedulesBatchResponse, error) {
	response := &model.CreateReelSchedulesBatchResponse{
		Successful: []model.ReelSchedule{},
		Failed:     []model.BatchScheduleError{},
		Total:      len(args.Schedules),
	}

	for _, scheduleItem := range args.Schedules {
		reelBaseInfo, err := s.reelRepo.GetReelResponseFromDB(ctx, scheduleItem.ReelID, &userID, "", nil)
		if err != nil {
			return nil, err
		}
		if reelBaseInfo == nil || reelBaseInfo.ApprovingStatus != model.ReelApprovingStatusApproved {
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
			ID:          bson.NewObjectID(),
			ReelID:      scheduleItem.ReelID,
			ScheduledAt: scheduleItem.ScheduledAt,
			Status:      model.ReelScheduleStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			CreatedBy:   userID,
		}

		result, err := s.reelRepo.CreateReelSchedule(ctx, schedule)
		if err != nil {
			response.Failed = append(response.Failed, model.BatchScheduleError{
				ReelID:      scheduleItem.ReelID,
				ScheduledAt: scheduleItem.ScheduledAt.Format(time.RFC3339),
				Error:       err.Error(),
			})
		} else {
			response.Successful = append(response.Successful, result)
		}
	}

	response.SuccessCount = len(response.Successful)
	response.FailureCount = len(response.Failed)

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
			ID:          bson.NewObjectID(),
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
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		schedules, err = s.reelRepo.FindReelSchedules(ctx, filter, options.Find().SetLimit(50))
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		importSchedules, err = s.reelRepo.FindReelSchedules(ctx, importFilter, options.Find().SetLimit(50))
		if err != nil {
			return
		}
	}()
	wg.Wait()

	for _, schedule := range schedules {
		if err := s.publishReel(ctx, schedule); err != nil {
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

	for _, importSchedule := range importSchedules {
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

		importResp, err := s.peertube.ImportVideoByURL(ctx, importReq, userToken.AccessToken)
		if err != nil {
			global.Logger.Error("Failed to import video", zap.Error(err),
				zap.String("schedule_id", importSchedule.ID.Hex()),
				zap.String("user_id", importSchedule.CreatedBy),
			)
			continue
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
			continue
		}

		s.reelRepo.UpdateReelImportSchedule(ctx, importSchedule.ID, bson.M{
			"status":     "published",
			"updated_at": time.Now(),
		})
	}

	return nil
}

func (s *reelScheduleServiceImpl) publishReel(ctx context.Context, schedule model.ReelSchedule) error {
	reel, err := s.reelRepo.FindOneByID(ctx, schedule.ReelID, &bson.M{})
	if err == nil && reel.PeerTubeVideoUUID != nil {
		pc := httpclient.NewPeerTubeClient()
		adminToken, err := pc.GetAdminToken(ctx)
		if err != nil {
			global.Logger.Error("Failed to get admin token to publish reel", zap.Error(err))
		}
		err = s.peertube.UpdateVideoStatusInPeerTube(ctx, *reel.PeerTubeVideoUUID, model.PTPublic, adminToken.AccessToken)
		if err != nil {
			global.Logger.Error("Failed to update PeerTube video privacy", zap.Error(err))
		} else {
			reel.Status = model.Published
			reel.UpdatedAt = time.Now()
			reel.ScheduledAt = &schedule.ScheduledAt

			err := s.reelRepo.UpdateReelByID(ctx, schedule.ReelID, reel)
			if err != nil {
				return fmt.Errorf("failed to update reel status to published: %w", err)
			}

			logEntry := model.Log{
				Who:    schedule.CreatedBy,
				Action: model.LogActionPublishReelFromSchedule,
				Before: map[string]interface{}{
					"reel_id":         schedule.ReelID,
					"schedule_id":     schedule.ID.Hex(),
					"previous_status": "draft",
				},
				After: map[string]interface{}{
					"reel_id":      schedule.ReelID,
					"schedule_id":  schedule.ID.Hex(),
					"status":       "published",
					"published_at": time.Now(),
				},
			}
			if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
				global.Logger.Error("Failed to create log entry for publish reel from schedule", zap.Error(err))
			}
		}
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
			"video_uuid":  reelImport.VideoUUID,
			"status":      model.ReelScheduleStatusImported,
		},
		After: map[string]interface{}{
			"schedule_id":  importSchedule.ID.Hex(),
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
