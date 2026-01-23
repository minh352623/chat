package logs

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	ILogService interface {
		CreateLog(ctx context.Context, log model.Log) error
		GetLogsByAction(ctx context.Context, req vo.GetLogsByActionReq) ([]model.Log, error)
	}
)

var (
	localLogService ILogService
)

func InitLogService(logService ILogService) {
	localLogService = logService
}

func LogService() ILogService {
	if localLogService == nil {
		panic("LogService not initialized")
	}
	return localLogService
}
