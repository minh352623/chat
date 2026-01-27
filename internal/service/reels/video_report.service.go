package reels

import (
	"context"
	"ecom/internal/model"
)

type (
	IVideoReportService interface {
		// Report Reasons
		CreateReportReason(ctx context.Context, args model.CreateReportReasonArgs) (*model.ReportReason, error)
		UpdateReportReason(ctx context.Context, reasonID string, args model.UpdateReportReasonArgs) (*model.ReportReason, error)
		DeleteReportReason(ctx context.Context, reasonID string) error
		GetReportReasonByID(ctx context.Context, reasonID string) (*model.ReportReason, error)
		ListReportReasons(ctx context.Context, params model.ReportReasonCursorParams) (*model.ReportReasonCursorResponse, error)

		// Video Reports
		CreateVideoReport(ctx context.Context, userInfo *model.JwtPayloadKc, args model.CreateVideoReportArgs) (*model.VideoReport, error)
		CreateVideoReportWithReasons(ctx context.Context, userID string, args model.CreateVideoReportWithReasonsArgs) (*model.CreateVideoReportWithReasonsResponse, error)
		GetVideoReportByID(ctx context.Context, reportID string) (*model.VideoReportDetail, error)
		GetReportsByVideoID(ctx context.Context, videoID string, userID string) (*model.VideoReportDetailWithVideoInfo, error)
		GetReportedVideosGrouped(ctx context.Context, params model.ReportedVideosGroupPaginationParams) (*model.ReportedVideosGroupCursorResponse, error)
		MarkReportsAsReviewed(ctx context.Context, args model.MarkReportsReviewedArgs, userID string) (*model.MarkReportsReviewedResponse, error)

		// Video Hidden Status
		UpdateVideoHiddenStatus(ctx context.Context, videoID string, isHidden bool, userID string) error
		UpdateMultipleVideosHiddenStatus(ctx context.Context, args model.UpdateVideoHiddenStatusArgs, userID string) ([]model.UpdateVideoHiddenStatusResponse, error)
	}
)

var localVideoReportService IVideoReportService

func InitVideoReportService(service IVideoReportService) {
	localVideoReportService = service
}

func VideoReportService() IVideoReportService {
	if localVideoReportService == nil {
		panic("IVideoReportService not initialized")
	}
	return localVideoReportService
}
