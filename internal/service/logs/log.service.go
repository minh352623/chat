package logs

import (
	"context"
	"ecom/internal/model"
)

type (
	ILogService interface {
		CreateLog(log model.Log) error
		GetLogsByAction(ctx context.Context, action string) ([]model.Log, error)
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
