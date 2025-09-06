package repo

import (
	"context"
	"ecom/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	MessageCollection = "messages"
)

type MessageRepository struct {
	db *mongo.Database
}

type IMessageRepository interface {
	CreateMessage(message *model.Message) (*model.Message, error)
	GetMessagesByRoomID(roomID string, limit int, lastTimeMessage time.Time) ([]*model.Message, error)
	CountMessagesByRoomID(roomID string) (int64, error)
}

func NewMessageRepository(db *mongo.Database) IMessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(message *model.Message) (*model.Message, error) {
	result, err := r.db.Collection(MessageCollection).InsertOne(context.TODO(), message)
	if err != nil {
		return nil, err
	}
	message.ID = result.InsertedID.(string)
	return message, nil
}

func (r *MessageRepository) GetMessagesByRoomID(roomID string, limit int, lastTimeMessage time.Time) ([]*model.Message, error) {
	messages := []*model.Message{}
	// order by timestamp desc
	// limit 10
	// cursor lastTimeMessage, i want timestamp < lastTimeMessage
	filter := bson.M{
		"room_id": roomID,
	}
	if !lastTimeMessage.IsZero() {
		filter["timestamp"] = bson.M{"$lt": lastTimeMessage}
	}

	findOptions := options.Find().
		SetSort(bson.M{"timestamp": -1}). // newest first
		SetLimit(int64(limit))

	cursor, err := r.db.Collection(MessageCollection).Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) CountMessagesByRoomID(roomID string) (int64, error) {
	filter := bson.M{
		"room_id": roomID,
	}
	count, err := r.db.Collection(MessageCollection).CountDocuments(context.TODO(), filter)
	if err != nil {
		return 0, err
	}
	return count, nil
}
