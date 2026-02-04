package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"time"

	"github.com/google/uuid"
)

type reportServiceImpl struct {
	reportRepo repo.IReportMessageRepository
}

func NewReportServiceImpl(reportRepo repo.IReportMessageRepository) chat.IReportService {
	return &reportServiceImpl{
		reportRepo: reportRepo,
	}
}

func (s *reportServiceImpl) CreateReport(ctx context.Context, report *model.ReportMessage) error {
	report.ID = uuid.New().String()
	report.Status = model.MessageReportStatusPending
	report.CreatedAt = time.Now()
	report.UpdatedAt = time.Now()
	return s.reportRepo.Create(report)
}

func (s *reportServiceImpl) GetReportsByMessageID(ctx context.Context, messageID string) ([]*model.ReportMessage, error) {
	return s.reportRepo.GetByMessageID(messageID)
}
