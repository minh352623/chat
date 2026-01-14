package repo

import (
	"context"
	"ecom/internal/model"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ChatRoomUserCollection = "chat_room_users"

type IChatRoomUserRepository interface {
	CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error
	UpdateMessageNewCount(roomID string, userID string, messageNewCount int, apiKey string) error
	GetNumberOfMessageNew(roomID string, userID string, apiKey string) (int, error)
	GetChatRoomUserByRoomIDAndUserID(roomID string, userID string, apiKey string) (*model.ChatRoomUser, error)
	GetChatRoomUserByUserID(userID string, onlyUnread bool, apiKey string) (*[]model.ChatRoomUser, error)
}

type chatRoomUserRepository struct {
	db *mongo.Database
}

func NewChatRoomUserRepository(db *mongo.Database) IChatRoomUserRepository {
	return &chatRoomUserRepository{db: db}
}

func (r *chatRoomUserRepository) CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error {
	_, err := r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), chatRoomUser)
	return err
}

func (r *chatRoomUserRepository) UpdateMessageNewCount(roomID string, userID string, messageNewCount int, apiKey string) error {
	// check exits then update if not then create
	exists, err := r.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey)
	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	if exists != nil {
		_, err = r.db.Collection(ChatRoomUserCollection).UpdateOne(context.TODO(), filter, bson.M{"$set": bson.M{"message_new_count": messageNewCount}})
		return err
	}
	_, err = r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), &model.ChatRoomUser{
		ID:              uuid.New().String(),
		ChatRoomID:      roomID,
		UserID:          userID,
		ApiKey:          apiKey,
		MessageNewCount: messageNewCount,
	})
	return err
}

func (r *chatRoomUserRepository) GetNumberOfMessageNew(roomID string, userID string, apiKey string) (int, error) {
	chatRoomUser := &model.ChatRoomUser{}
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), filter).Decode(chatRoomUser)
	if err != nil {
		return 0, err
	}
	return chatRoomUser.MessageNewCount, nil
}

func (r *chatRoomUserRepository) GetChatRoomUserByRoomIDAndUserID(roomID string, userID string, apiKey string) (*model.ChatRoomUser, error) {
	chatRoomUser := &model.ChatRoomUser{}
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), filter).Decode(chatRoomUser)
	if err != nil {
		return nil, err
	}
	return chatRoomUser, nil
}

func (r *chatRoomUserRepository) GetChatRoomUserByUserID(userID string, onlyUnread bool, apiKey string) (*[]model.ChatRoomUser, error) {
	chatRoomUsers := &[]model.ChatRoomUser{}
	// if onlyUnread is true, then filter message_new_count > 0
	filter := bson.M{"user_id": userID}
	if onlyUnread {
		filter["message_new_count"] = bson.M{"$gt": 0}
	}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	cursor, err := r.db.Collection(ChatRoomUserCollection).Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	err = cursor.All(context.TODO(), chatRoomUsers)
	if err != nil {
		return nil, err
	}
	return chatRoomUsers, nil
}
