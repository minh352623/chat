package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var ReportMessageCollection = "report_messages"

type IReportMessageRepository interface {
	Create(report *model.ReportMessage) error
	GetByMessageID(messageID string) ([]*model.ReportMessage, error)
	GetByReporterID(reporterID string) ([]*model.ReportMessage, error)
	CheckPendingReport(ctx context.Context, messageID, reporterID string) (bool, error)
}

type reportMessageRepository struct {
	db *mongo.Database
}

func NewReportMessageRepository(db *mongo.Database) IReportMessageRepository {
	return &reportMessageRepository{db: db}
}

func (r *reportMessageRepository) Create(report *model.ReportMessage) error {
	_, err := r.db.Collection(ReportMessageCollection).InsertOne(context.TODO(), report)
	return err
}

func (r *reportMessageRepository) GetByMessageID(messageID string) ([]*model.ReportMessage, error) {
	reports := []*model.ReportMessage{}
	filter := bson.M{"message_id": messageID}
	opts := options.Find().SetSort(bson.M{"created_at": -1})
	cursor, err := r.db.Collection(ReportMessageCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

func (r *reportMessageRepository) GetByReporterID(reporterID string) ([]*model.ReportMessage, error) {
	reports := []*model.ReportMessage{}
	filter := bson.M{"reporter_id": reporterID}
	opts := options.Find().SetSort(bson.M{"created_at": -1})
	cursor, err := r.db.Collection(ReportMessageCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

func (r *reportMessageRepository) CheckPendingReport(ctx context.Context, messageID, reporterID string) (bool, error) {
	filter := bson.M{
		"message_id":  messageID,
		"reporter_id": reporterID,
		"status":      model.MessageReportStatusPending,
	}
	count, err := r.db.Collection(ReportMessageCollection).CountDocuments(ctx, filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
