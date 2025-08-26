package repo

import (
	"context"
	"ecom/internal/model"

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
	CreateMessage(message *model.Message) error
	GetMessagesByRoomID(roomID string) ([]*model.Message, error)
}

func NewMessageRepository(db *mongo.Database) IMessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(message *model.Message) error {
	_, err := r.db.Collection(MessageCollection).InsertOne(context.TODO(), message)
	return err
}

func (r *MessageRepository) GetMessagesByRoomID(roomID string) ([]*model.Message, error) {
	messages := []*model.Message{}
	// order by timestamp desc
	filter := bson.M{
		"room_id": roomID,
	}
	cursor, err := r.db.Collection(MessageCollection).Find(context.TODO(), filter, options.Find().SetSort(bson.M{"timestamp": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	cursor.All(context.TODO(), &messages)
	return messages, err
}
