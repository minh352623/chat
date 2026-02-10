package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/domain"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type reportServiceImpl struct {
	reportRepo repo.IReportMessageRepository
}

func NewReportServiceImpl(reportRepo repo.IReportMessageRepository) chat.IReportService {
	return &reportServiceImpl{
		reportRepo: reportRepo,
	}
}

func (s *reportServiceImpl) CreateReport(ctx context.Context, report *model.ReportMessage, apiKey string) error {
	// 1. Verify if message exists
	_, err := chat.ChatInfo().GetMessageById(ctx, report.MessageID, apiKey)
	if err != nil {
		global.Logger.Error("failed to get message by id", zap.Error(err))
		return domain.ErrMessageNotFound
	}

	// 2. Check if a pending report already exists for this message by the same reporter
	isPending, err := s.reportRepo.CheckPendingReport(ctx, report.MessageID, report.ReporterID)
	if err != nil {
		return err
	}
	if isPending {
		return domain.ErrReportPending
	}

	report.ID = uuid.New().String()
	report.Status = model.MessageReportStatusPending
	report.CreatedAt = time.Now()
	report.UpdatedAt = time.Now()
	return s.reportRepo.Create(report)
}

func (s *reportServiceImpl) GetReportsByMessageID(ctx context.Context, messageID string) ([]*model.ReportMessage, error) {
	return s.reportRepo.GetByMessageID(messageID)
}
