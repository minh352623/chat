package repo

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var LogsCollection = "logs"

type ILogsRepository interface {
	CreateLog(ctx context.Context, log model.Log) error
	GetLogByID(ctx context.Context, logID string) (*model.Log, error)
	GetLogsByAction(ctx context.Context, filter bson.M) ([]model.Log, error)
	GetLogsPaginated(ctx context.Context, filter bson.M, page, limit int) (vo.GetLogsPaginatedRes, error)
	CountLogs(ctx context.Context, filter bson.M) (int64, error)
}

type logsRepository struct {
	db *mongo.Database
}

func NewLogsRepository(db *mongo.Database) ILogsRepository {
	return &logsRepository{db: db}
}

func (r *logsRepository) CreateLog(ctx context.Context, log model.Log) error {
	_, err := r.db.Collection(LogsCollection).InsertOne(ctx, log)
	return err
}

func (r *logsRepository) GetLogByID(ctx context.Context, logID string) (*model.Log, error) {
	var log model.Log
	err := r.db.Collection(LogsCollection).FindOne(ctx, bson.M{"_id": logID}).Decode(&log)
	if err != nil {
		return nil, err
	}

	return &log, nil
}

func (r *logsRepository) GetLogsByAction(ctx context.Context, filter bson.M) ([]model.Log, error) {
	cursor, err := r.db.Collection(LogsCollection).Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var logs []model.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *logsRepository) CountLogs(ctx context.Context, filter bson.M) (int64, error) {
	return r.db.Collection(LogsCollection).CountDocuments(ctx, filter)
}

func (r *logsRepository) GetLogsPaginated(ctx context.Context, filter bson.M, page, limit int) (vo.GetLogsPaginatedRes, error) {
	// Calculate total items and pages
	totalItems, err := r.CountLogs(ctx, filter)
	if err != nil {
		return vo.GetLogsPaginatedRes{}, err
	}

	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	skip := (page - 1) * limit

	opts := options.Find().
		SetSort(bson.D{{"created_at", -1}})

	opts.SetLimit(int64(limit))
	opts.SetSkip(int64(skip))

	cursor, err := r.db.Collection(LogsCollection).Find(ctx, filter, opts)
	if err != nil {
		return vo.GetLogsPaginatedRes{}, err
	}
	defer cursor.Close(ctx)

	var logs []model.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return vo.GetLogsPaginatedRes{}, err
	}

	// Convert to interface{} slice for response
	data := make([]interface{}, len(logs))
	for i, log := range logs {
		data[i] = log
	}

	return vo.GetLogsPaginatedRes{
		Logs: data,
		Meta: vo.PaginationMeta{
			CurrentPage: page,
			PerPage:     limit,
			TotalPages:  totalPages,
			TotalItems:  totalItems,
		},
	}, nil
}
