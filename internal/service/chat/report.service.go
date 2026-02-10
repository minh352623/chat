package chat

import (
	"context"
	"ecom/internal/model"
)

type IReportService interface {
	CreateReport(ctx context.Context, report *model.ReportMessage, apiKey string) error
	GetReportsByMessageID(ctx context.Context, messageID string) ([]*model.ReportMessage, error)
}

var localReportService IReportService

func InitReportService(reportService IReportService) {
	localReportService = reportService
}

func ReportService() IReportService {
	if localReportService == nil {
		panic("ReportService not initialized")
	}
	return localReportService
}
