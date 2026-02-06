package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/logs"
	"ecom/internal/service/reels"
	"ecom/internal/utils"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type videoReportServiceImpl struct {
	videoReportRepo repo.IVideoReportRepository
	reelRepo        repo.IReelRepository
}

func NewVideoReportServiceImpl(
	videoReportRepo repo.IVideoReportRepository,
	reelRepo repo.IReelRepository,
) reels.IVideoReportService {
	return &videoReportServiceImpl{
		videoReportRepo: videoReportRepo,
		reelRepo:        reelRepo,
	}
}

// Report Reasons Implementation

func (s *videoReportServiceImpl) CreateReportReason(ctx context.Context, args model.CreateReportReasonArgs) (*model.ReportReason, error) {
	reason := model.ReportReason{
		Title:       args.Title,
		Description: args.Description,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	created, err := s.videoReportRepo.CreateReportReason(ctx, reason)
	if err != nil {
		global.Logger.Error("Failed to create report reason", zap.Error(err))
		return nil, err
	}

	return &created, nil
}

func (s *videoReportServiceImpl) UpdateReportReason(ctx context.Context, reasonID string, args model.UpdateReportReasonArgs) (*model.ReportReason, error) {
	objectID, err := bson.ObjectIDFromHex(reasonID)
	if err != nil {
		return nil, fmt.Errorf("invalid reason ID: %w", err)
	}

	update := bson.M{}
	if args.Title != nil {
		update["title"] = *args.Title
	}
	if args.Description != nil {
		update["description"] = *args.Description
	}
	if args.IsActive != nil {
		update["is_active"] = *args.IsActive
	}

	if len(update) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	err = s.videoReportRepo.UpdateReportReason(ctx, objectID, update)
	if err != nil {
		global.Logger.Error("Failed to update report reason", zap.Error(err))
		return nil, err
	}

	return s.GetReportReasonByID(ctx, reasonID)
}

func (s *videoReportServiceImpl) DeleteReportReason(ctx context.Context, reasonID string) error {
	objectID, err := bson.ObjectIDFromHex(reasonID)
	if err != nil {
		return fmt.Errorf("invalid reason ID: %w", err)
	}

	return s.videoReportRepo.DeleteReportReason(ctx, objectID)
}

func (s *videoReportServiceImpl) GetReportReasonByID(ctx context.Context, reasonID string) (*model.ReportReason, error) {
	objectID, err := bson.ObjectIDFromHex(reasonID)
	if err != nil {
		return nil, fmt.Errorf("invalid reason ID: %w", err)
	}

	reason, err := s.videoReportRepo.FindReportReasonByID(ctx, objectID)
	if err != nil {
		return nil, err
	}

	return &reason, nil
}

func (s *videoReportServiceImpl) ListReportReasons(ctx context.Context, params model.ReportReasonCursorParams) (*model.ReportReasonCursorResponse, error) {
	return s.videoReportRepo.GetReportReasonsWithCursor(ctx, params)
}

// Video Reports Implementation

func (s *videoReportServiceImpl) CreateVideoReport(ctx context.Context, userInfo *model.JwtPayloadKc, args model.CreateVideoReportArgs) (*model.VideoReport, error) {
	// Validate that the video exists
	reelBaseInfo, err := s.reelRepo.FindOneByID(ctx, args.VideoID, &bson.M{})
	if err != nil {
		return nil, fmt.Errorf("video not found: %w", err)
	}

	// Validate that the reason exists
	reasonID, err := bson.ObjectIDFromHex(args.ReasonID)
	if err != nil {
		return nil, fmt.Errorf("invalid reason ID: %w", err)
	}

	_, err = s.videoReportRepo.FindReportReasonByID(ctx, reasonID)
	if err != nil {
		return nil, fmt.Errorf("report reason not found: %w", err)
	}

	userID := userInfo.Sub.String()

	// Build reporter info from JWT payload
	reporterName := userInfo.GivenName
	if userInfo.FamilyName != "" {
		if reporterName != "" {
			reporterName += " " + userInfo.FamilyName
		} else {
			reporterName = userInfo.FamilyName
		}
	}

	report := model.VideoReport{
		VideoID:      args.VideoID,
		ReasonID:     args.ReasonID,
		UserReporter: userID,
		ReporterInfo: &model.ReporterInfo{
			UserID:   userID,
			Email:    userInfo.Email,
			Name:     reporterName,
			Username: userInfo.PreferredUsername,
		},
		Description: args.Description,
		Status:      model.ReportStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	created, err := s.videoReportRepo.CreateVideoReport(ctx, report)
	if err != nil {
		global.Logger.Error("Failed to create video report", zap.Error(err))
		return nil, err
	}

	// Log the action
	logEntry := utils.CreateLogEntryFromReel(*userInfo, model.LogActionCreateVideoReport, &reelBaseInfo, model.LogStatusSuccess, nil)
	logEntry.After.(map[string]interface{})["video_id"] = args.VideoID
	logEntry.After.(map[string]interface{})["reason_id"] = args.ReasonID
	logEntry.After.(map[string]interface{})["report_id"] = created.ID.Hex()
	logEntry.After.(map[string]interface{})["reporter_info"] = created.ReporterInfo
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for create video", zap.Error(err))
	}

	return &created, nil
}

func (s *videoReportServiceImpl) CreateVideoReportWithReasons(ctx context.Context, userID string, args model.CreateVideoReportWithReasonsArgs) (*model.CreateVideoReportWithReasonsResponse, error) {
	// Validate that the video exists
	_, err := s.reelRepo.FindOneByID(ctx, args.VideoID, &bson.M{})
	if err != nil {
		return nil, fmt.Errorf("video not found: %w", err)
	}

	response := &model.CreateVideoReportWithReasonsResponse{
		VideoID: args.VideoID,
		Reports: make([]model.CreateVideoReportWithReasonsItem, 0, len(args.ReasonIDs)),
		Success: 0,
		Failed:  0,
	}

	reportIDs := make([]string, 0)

	for _, reasonID := range args.ReasonIDs {
		item := model.CreateVideoReportWithReasonsItem{
			ReasonID: reasonID,
		}

		// Validate that the reason exists
		reasonObjID, err := bson.ObjectIDFromHex(reasonID)
		if err != nil {
			item.Success = false
			item.Error = "invalid reason ID format"
			response.Reports = append(response.Reports, item)
			response.Failed++
			continue
		}

		_, err = s.videoReportRepo.FindReportReasonByID(ctx, reasonObjID)
		if err != nil {
			item.Success = false
			item.Error = "report reason not found"
			response.Reports = append(response.Reports, item)
			response.Failed++
			continue
		}

		report := model.VideoReport{
			VideoID:      args.VideoID,
			ReasonID:     reasonID,
			UserReporter: userID,
			Description:  args.Description,
			Status:       model.ReportStatusPending,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		created, err := s.videoReportRepo.CreateVideoReport(ctx, report)
		if err != nil {
			item.Success = false
			item.Error = err.Error()
			response.Reports = append(response.Reports, item)
			response.Failed++
			continue
		}

		item.Success = true
		item.ReportID = created.ID.Hex()
		response.Reports = append(response.Reports, item)
		response.Success++
		reportIDs = append(reportIDs, created.ID.Hex())
	}

	// Log the action
	logs.LogService().CreateLog(ctx, model.Log{
		Who:    userID,
		Action: model.LogActionCreateVideoReport,
		After: map[string]interface{}{
			"video_id":   args.VideoID,
			"reason_ids": args.ReasonIDs,
			"report_ids": reportIDs,
			"success":    response.Success,
			"failed":     response.Failed,
		},
	})

	return response, nil
}

func (s *videoReportServiceImpl) GetVideoReportByID(ctx context.Context, reportID string) (*model.VideoReportDetail, error) {
	objectID, err := bson.ObjectIDFromHex(reportID)
	if err != nil {
		return nil, fmt.Errorf("invalid report ID: %w", err)
	}

	report, err := s.videoReportRepo.FindVideoReportByID(ctx, objectID)
	if err != nil {
		return nil, err
	}

	detail := &model.VideoReportDetail{
		VideoReport: report,
	}

	// Get reason info
	reasonID, err := bson.ObjectIDFromHex(report.ReasonID)
	if err == nil {
		reason, err := s.videoReportRepo.FindReportReasonByID(ctx, reasonID)
		if err == nil {
			detail.Reason = &reason
		}
	}

	return detail, nil
}

func (s *videoReportServiceImpl) GetReportsByVideoID(ctx context.Context, videoID string, userID string) (*model.VideoReportDetailWithVideoInfo, error) {
	reports, err := s.videoReportRepo.FindVideoReportsByVideoID(ctx, videoID)
	if err != nil {
		return nil, err
	}

	// Get video info once for all reports (same video)
	var videoInfo *model.ReelResponse
	videoResponse, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, videoID, &userID, "", nil)
	fmt.Println(err)
	if err == nil {
		videoInfo = videoResponse
	}

	var details []model.VideoReportDetail
	for _, report := range reports {
		detail := model.VideoReportDetail{
			VideoReport: report,
		}

		// Get reason info
		reasonID, err := bson.ObjectIDFromHex(report.ReasonID)
		if err == nil {
			reason, err := s.videoReportRepo.FindReportReasonByID(ctx, reasonID)
			if err == nil {
				detail.Reason = &reason
			}
		}

		details = append(details, detail)
	}

	return &model.VideoReportDetailWithVideoInfo{
		Reports:   details,
		VideoInfo: videoInfo,
	}, nil
}

func (s *videoReportServiceImpl) GetReportedVideosGrouped(ctx context.Context, params model.ReportedVideosGroupPaginationParams) (*model.ReportedVideosGroupCursorResponse, error) {
	return s.videoReportRepo.GetReportedVideosGroupedWithCursor(ctx, params)
}

func (s *videoReportServiceImpl) MarkReportsAsReviewed(ctx context.Context, args model.MarkReportsReviewedArgs, userID string) (*model.MarkReportsReviewedResponse, error) {
	response, err := s.videoReportRepo.UpdateMultipleReportsStatus(ctx, args.ReportIDs, model.ReportStatusReviewed)
	if err != nil {
		global.Logger.Error("Failed to mark reports as reviewed", zap.Error(err))
		return nil, err
	}

	// Log the action
	logs.LogService().CreateLog(ctx, model.Log{
		Who:    userID,
		Action: model.LogActionUpdateVideoReportStatus,
		After: map[string]interface{}{
			"report_ids": args.ReportIDs,
			"status":     model.ReportStatusReviewed,
			"success":    response.Success,
			"failed":     response.Failed,
		},
	})

	return response, nil
}

// Video Hidden Status Implementation

func (s *videoReportServiceImpl) UpdateVideoHiddenStatus(ctx context.Context, videoID string, isHidden bool, userID string) error {
	// Validate that the video exists
	video, err := s.reelRepo.FindOneByID(ctx, videoID, &bson.M{})
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	err = s.videoReportRepo.UpdateVideoHiddenStatus(ctx, videoID, isHidden)
	logEntry := model.Log{}
	if err != nil {
		global.Logger.Error("Failed to update video hidden status", zap.Error(err))
		errStr := err.Error()
		logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: uuid.MustParse(userID)}, model.LogActionUpdateVideoHiddenStatus, &video, model.LogStatusFailed, &errStr)
	} else {
		logEntry = utils.CreateLogEntryFromReel(model.JwtPayloadKc{Sub: uuid.MustParse(userID)}, model.LogActionUpdateVideoHiddenStatus, &video, model.LogStatusSuccess, nil)

	}

	logEntry.Before.(map[string]interface{})["is_hidden"] = video.IsHidden
	logEntry.After.(map[string]interface{})["is_hidden"] = isHidden

	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
	}

	return err
}

func (s *videoReportServiceImpl) UpdateMultipleVideosHiddenStatus(ctx context.Context, args model.UpdateVideoHiddenStatusArgs, userID string) ([]model.UpdateVideoHiddenStatusResponse, error) {
	responses, err := s.videoReportRepo.UpdateMultipleVideosHiddenStatus(ctx, args.VideoIDs, args.IsHidden)
	if err != nil {
		global.Logger.Error("Failed to update multiple videos hidden status", zap.Error(err))
		return nil, err
	}

	// Get successful video IDs
	successfulVideoIDs := make([]string, 0)
	for _, resp := range responses {
		if resp.Success {
			successfulVideoIDs = append(successfulVideoIDs, resp.VideoID)
		}
	}

	// Update report status based on hidden status
	// is_hidden: true -> resolved, is_hidden: false -> rejected
	if len(successfulVideoIDs) > 0 {
		var reportStatus model.ReportStatus
		if args.IsHidden {
			reportStatus = model.ReportStatusResolved
		} else {
			reportStatus = model.ReportStatusRejected
		}

		err = s.videoReportRepo.UpdateReportStatusByVideoIDs(ctx, successfulVideoIDs, reportStatus)
		if err != nil {
			global.Logger.Error("Failed to update report status for videos",
				zap.Error(err),
				zap.Strings("video_ids", successfulVideoIDs),
				zap.String("status", string(reportStatus)),
			)
			// Don't return error, just log it - the main operation succeeded
		}
	}

	// Log the action
	logs.LogService().CreateLog(ctx, model.Log{
		Who:    userID,
		Action: model.LogActionUpdateMultipleVideosHiddenStatus,
		After: map[string]interface{}{
			"video_ids": args.VideoIDs,
			"is_hidden": args.IsHidden,
			"responses": responses,
		},
	})

	return responses, nil
}
