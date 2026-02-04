package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/logs"
	"ecom/internal/vo"
	"net"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type logImplService struct {
	logsRepository repo.ILogsRepository
}

func NewLogImplService(logsRepository repo.ILogsRepository) logs.ILogService {
	return &logImplService{logsRepository: logsRepository}
}

func (s *logImplService) CreateLog(ctx context.Context, log model.Log) error {
	log.ID = uuid.New().String()
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	if log.UpdatedAt.IsZero() {
		log.UpdatedAt = time.Now()
	}

	// Extract IP address from Gin context if available
	if ginCtx, ok := ctx.(*gin.Context); ok {
		clientIP := ginCtx.ClientIP()
		if clientIP == "" {
			clientIP = ginCtx.Request.RemoteAddr
		}

		if host, _, err := net.SplitHostPort(clientIP); err == nil {
			clientIP = host
		}

		log.IPAddress = clientIP
	}

	before := make(map[string]interface{})
	after := make(map[string]interface{})

	if _, ok := before["items"]; !ok {
		before["items"] = []interface{}{log.Before}
	} else {
		before["items"] = append(before["items"].([]interface{}), log.Before)
	}
	if _, ok := after["items"]; !ok {
		after["items"] = []interface{}{log.After}
	} else {
		after["items"] = append(after["items"].([]interface{}), log.After)
	}

	if _, ok := log.After.(map[string]interface{})["items"]; !ok {
		log.After = after
		log.Before = before
	}

	return s.logsRepository.CreateLog(ctx, log)
}

func (s *logImplService) GetLogByID(ctx context.Context, logID string) (*model.Log, error) {
	return s.logsRepository.GetLogByID(ctx, logID)
}

func (s *logImplService) GetLogsByAction(ctx context.Context, req vo.GetLogsByActionReq) ([]model.Log, error) {
	return s.logsRepository.GetLogsByAction(ctx, bson.M{"action": req.Action, "created_at": bson.M{"$gte": req.FromDate, "$lte": req.ToDate}})
}

func (s *logImplService) GetLogsPaginated(ctx context.Context, req vo.GetLogsPaginatedReq) (vo.GetLogsPaginatedRes, error) {
	filter := bson.M{}

	if len(req.Actions) > 0 {
		filter["action"] = bson.M{"$in": req.Actions}
	}

	if len(req.Platforms) > 0 {
		filter["after.platforms"] = bson.M{"$in": req.Platforms}
	}

	if req.FromDate != nil && req.ToDate != nil {
		filter["created_at"] = bson.M{"$gte": *req.FromDate, "$lte": *req.ToDate}
	} else if req.FromDate != nil {
		filter["created_at"] = bson.M{"$gte": *req.FromDate}
	} else if req.ToDate != nil {
		filter["created_at"] = bson.M{"$lte": *req.ToDate}
	}

	if req.UpdatedFromDate != nil && req.UpdatedToDate != nil {
		filter["updated_at"] = bson.M{"$gte": *req.UpdatedFromDate, "$lte": *req.UpdatedToDate}
	} else if req.UpdatedFromDate != nil {
		filter["updated_at"] = bson.M{"$gte": *req.UpdatedFromDate}
	} else if req.UpdatedToDate != nil {
		filter["updated_at"] = bson.M{"$lte": *req.UpdatedToDate}
	}

	if req.Search != "" {
		searchRegex := bson.M{"$regex": req.Search, "$options": "i"}
		filter["$or"] = []bson.M{
			{"after.title": searchRegex},
			{"after.description": searchRegex},
			{"after.items": bson.M{"$elemMatch": bson.M{"title": searchRegex}}},
			{"after.items": bson.M{"$elemMatch": bson.M{"description": searchRegex}}},
		}
	}

	if req.Page == nil {
		defaultPage := 1
		req.Page = &defaultPage
	}
	if req.Limit == nil {
		defaultLimit := 50
		req.Limit = &defaultLimit
	}

	return s.logsRepository.GetLogsPaginated(ctx, filter, *req.Page, *req.Limit)
}
