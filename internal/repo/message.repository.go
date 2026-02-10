package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/redis"
	"encoding/json"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

var (
	MessageCollection        = "messages"
	MessageUnsendsCollection = "message_unsends"
	cacheKeyLastMessage      = "last_message_%s"
)

type IMessageRepository interface {
	CreateMessage(ctx context.Context, message *model.Message) (*model.Message, error)
	GetMessagesByRoomID(roomID string, limit int, lastTimeMessage time.Time) ([]*model.Message, error)
	CountMessagesByRoomID(roomID string) (int64, error)
	GetLastMessageByRoomID(roomID string) (*model.Message, error)
	GetNewMessagesFromPoint(roomID string, point time.Time, order string, limit int) ([]*model.Message, error)
	GetMessageById(messageID string) (*model.Message, error)
	UnsendMessage(roomID string, messageID string) error
}

type messageRepository struct {
	db *mongo.Database
}

func NewMessageRepository(db *mongo.Database) IMessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) GetMessageById(messageID string) (*model.Message, error) {
	message := &model.Message{}
	err := r.db.Collection(MessageCollection).FindOne(context.TODO(), bson.M{"_id": messageID}).Decode(message)
	if err != nil {
		return nil, err
	}
	// Apply unsent status
	r.applyUnsentStatus([]*model.Message{message})
	return message, nil
}

func (r *messageRepository) CreateMessage(ctx context.Context, message *model.Message) (*model.Message, error) {
	result, err := r.db.Collection(MessageCollection).InsertOne(ctx, message)
	if err != nil {
		return nil, err
	}
	message.ID = result.InsertedID.(string)
	return message, nil
}

func (r *messageRepository) GetMessagesByRoomID(roomID string, limit int, lastTimeMessage time.Time) ([]*model.Message, error) {
	messages := []*model.Message{}
	filter := bson.M{
		"room_id": roomID,
	}
	if !lastTimeMessage.IsZero() {
		filter["timestamp"] = bson.M{"$lt": lastTimeMessage}
	}

	findOptions := options.Find().
		SetSort(bson.M{"timestamp": -1}).
		SetLimit(int64(limit))

	cursor, err := r.db.Collection(MessageCollection).Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	// Apply unsent status
	r.applyUnsentStatus(messages)

	return messages, nil
}

func (r *messageRepository) CountMessagesByRoomID(roomID string) (int64, error) {
	filter := bson.M{
		"room_id": roomID,
	}
	count, err := r.db.Collection(MessageCollection).CountDocuments(context.TODO(), filter)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *messageRepository) GetLastMessageByRoomID(roomID string) (*model.Message, error) {
	message := &model.Message{}
	cacheKey := fmt.Sprintf(cacheKeyLastMessage, roomID)
	cacheValue, err := redis.RedisService().Get(context.TODO(), cacheKey)
	if err == nil && cacheValue != "" {
		if err := json.Unmarshal([]byte(cacheValue), &message); err == nil {
			// Apply unsent status even for cached messages
			r.applyUnsentStatus([]*model.Message{message})
			return message, nil
		}
	}
	findOneOptions := options.FindOne().
		SetSort(bson.M{"timestamp": -1})
	err = r.db.Collection(MessageCollection).FindOne(context.TODO(), bson.M{"room_id": roomID}, findOneOptions).Decode(message)
	if err != nil {
		return nil, err
	}

	// Apply unsent status
	r.applyUnsentStatus([]*model.Message{message})

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("GetLastMessageByRoomID", zap.Any("error", r))
			}
		}()
		cacheValue, err := json.Marshal(message)
		if err != nil {
			return
		}
		err = redis.RedisService().Set(context.TODO(), cacheKey, string(cacheValue), time.Duration(60*60*24)*time.Second)
		if err != nil {
			return
		}
	}()
	return message, nil
}

func (r *messageRepository) GetNewMessagesFromPoint(roomID string, point time.Time, order string, limit int) ([]*model.Message, error) {
	messages := []*model.Message{}
	filter := bson.M{
		"room_id": roomID,
	}
	if order == "next" {
		filter["timestamp"] = bson.M{"$gt": point}
	} else {
		filter["timestamp"] = bson.M{"$lt": point}
	}
	findOptions := options.Find().
		SetSort(bson.M{"timestamp": 1}).
		SetLimit(int64(limit))
	cursor, err := r.db.Collection(MessageCollection).Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	// Apply unsent status
	r.applyUnsentStatus(messages)

	return messages, nil
}

// UnsendMessage marks a message as unsent by inserting into the separate
// "message_unsends" collection (regular collection, not time-series).
// Time-series collections do NOT support updating individual documents.
func (r *messageRepository) UnsendMessage(roomID string, messageID string) error {
	doc := bson.M{
		"_id":       messageID,
		"room_id":   roomID,
		"unsent_at": time.Now(),
	}
	_, err := r.db.Collection(MessageUnsendsCollection).InsertOne(context.TODO(), doc)
	if mongo.IsDuplicateKeyError(err) {
		return nil // Already unsent — idempotent
	}
	return err
}

// applyUnsentStatus checks the "message_unsends" collection and modifies
// messages in-place: setting content to "Tin nhắn đã bị thu hồi" and type to "removed".
func (r *messageRepository) applyUnsentStatus(messages []*model.Message) {
	if len(messages) == 0 {
		return
	}

	ids := make([]string, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}

	cursor, err := r.db.Collection(MessageUnsendsCollection).Find(
		context.TODO(),
		bson.M{"_id": bson.M{"$in": ids}},
	)
	if err != nil {
		return // Silently fail — messages will show normally
	}
	defer cursor.Close(context.TODO())

	unsentIDs := make(map[string]bool)
	for cursor.Next(context.TODO()) {
		var doc bson.M
		if err := cursor.Decode(&doc); err == nil {
			if id, ok := doc["_id"].(string); ok {
				unsentIDs[id] = true
			}
		}
	}

	for _, m := range messages {
		if unsentIDs[m.ID] {
			m.Content = "Tin nhắn đã bị thu hồi"
			m.Type = "removed"
		}
	}
}
