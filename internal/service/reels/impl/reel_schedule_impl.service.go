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
	"time"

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
	filter := bson.M{
		"status":       model.ReelScheduleStatusPending,
		"scheduled_at": bson.M{"$lte": time.Now()},
	}

	schedules, err := s.reelRepo.FindReelSchedules(ctx, filter, options.Find().SetLimit(50))
	if err != nil {
		return err
	}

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
			err := s.reelRepo.UpdateReelByID(ctx, schedule.ReelID, model.ReelBaseInfo{
				Status:    model.Published,
				UpdatedAt: time.Now(),
			})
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
