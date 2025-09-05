package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var LogsCollection = "logs"

type LogsRepository interface {
	CreateLog(log model.Log) error
	GetLogsByAction(ctx context.Context, action string) ([]model.Log, error)
}

type logsRepository struct {
	db *mongo.Database
}

func NewLogsRepository(db *mongo.Database) LogsRepository {
	return &logsRepository{db: db}
}

func (r *logsRepository) CreateLog(log model.Log) error {
	_, err := r.db.Collection(LogsCollection).InsertOne(context.TODO(), log)
	return err
}

func (r *logsRepository) GetLogsByAction(ctx context.Context, action string) ([]model.Log, error) {
	cursor, err := r.db.Collection(LogsCollection).Find(ctx, bson.M{"action": action})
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
