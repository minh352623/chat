package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/logs"
	"ecom/internal/vo"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type logImplService struct {
	logsRepository repo.ILogsRepository
}

func NewLogImplService(logsRepository repo.ILogsRepository) logs.ILogService {
	return &logImplService{logsRepository: logsRepository}
}

func (s *logImplService) CreateLog(log model.Log) error {
	log.ID = uuid.New().String()
	log.CreatedAt = time.Now()
	log.UpdatedAt = time.Now()
	return s.logsRepository.CreateLog(log)
}

func (s *logImplService) GetLogsByAction(ctx context.Context, req vo.GetLogsByActionReq) ([]model.Log, error) {
	return s.logsRepository.GetLogsByAction(ctx, bson.M{"action": req.Action, "created_at": bson.M{"$gte": req.FromDate, "$lte": req.ToDate}})
}
