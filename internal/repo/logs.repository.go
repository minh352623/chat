package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var LogsCollection = "logs"

type ILogsRepository interface {
	CreateLog(ctx context.Context, log model.Log) error
	GetLogsByAction(ctx context.Context, filter bson.M) ([]model.Log, error)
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
