package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/logs"
	"time"

	"github.com/google/uuid"
)

type logImplService struct {
	logsRepository repo.LogsRepository
}

func NewLogImplService(logsRepository repo.LogsRepository) logs.ILogService {
	return &logImplService{logsRepository: logsRepository}
}

func (s *logImplService) CreateLog(log model.Log) error {
	log.ID = uuid.New().String()
	log.CreatedAt = time.Now()
	log.UpdatedAt = time.Now()
	return s.logsRepository.CreateLog(log)
}

func (s *logImplService) GetLogsByAction(ctx context.Context, action string) ([]model.Log, error) {
	return s.logsRepository.GetLogsByAction(ctx, action)
}
