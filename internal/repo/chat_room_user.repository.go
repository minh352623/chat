package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ChatRoomUserCollection = "chat_room_users"

type ChatRoomUserRepository struct {
	db *mongo.Database
}

type IChatRoomUserRepository interface {
	CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error
	UpdateMessageNewCount(roomID string, userID string, messageNewCount int) error
	GetNumberOfMessageNew(roomID string, userID string) (int, error)
	GetChatRoomUserByRoomIDAndUserID(roomID string, userID string) (*model.ChatRoomUser, error)
	GetChatRoomUserByUserID(userID string) (*[]model.ChatRoomUser, error)
}

func NewChatRoomUserRepository(db *mongo.Database) IChatRoomUserRepository {
	return &ChatRoomUserRepository{db: db}
}

func (r *ChatRoomUserRepository) CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error {
	_, err := r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), chatRoomUser)
	return err
}

func (r *ChatRoomUserRepository) UpdateMessageNewCount(roomID string, userID string, messageNewCount int) error {
	// check exits then update if not then create
	exists, err := r.GetChatRoomUserByRoomIDAndUserID(roomID, userID)
	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}
	if exists != nil {
		_, err = r.db.Collection(ChatRoomUserCollection).UpdateOne(context.TODO(), bson.M{"chat_room_id": roomID, "user_id": userID}, bson.M{"$set": bson.M{"message_new_count": messageNewCount}})
		return err
	}
	_, err = r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), &model.ChatRoomUser{
		ChatRoomID:      roomID,
		UserID:          userID,
		MessageNewCount: messageNewCount,
	})
	return err
}

func (r *ChatRoomUserRepository) GetNumberOfMessageNew(roomID string, userID string) (int, error) {
	chatRoomUser := &model.ChatRoomUser{}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), bson.M{"chat_room_id": roomID, "user_id": userID}).Decode(chatRoomUser)
	if err != nil {
		return 0, err
	}
	return chatRoomUser.MessageNewCount, nil
}

func (r *ChatRoomUserRepository) GetChatRoomUserByRoomIDAndUserID(roomID string, userID string) (*model.ChatRoomUser, error) {
	chatRoomUser := &model.ChatRoomUser{}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), bson.M{"chat_room_id": roomID, "user_id": userID}).Decode(chatRoomUser)
	if err != nil {
		return nil, err
	}
	return chatRoomUser, nil
}

func (r *ChatRoomUserRepository) GetChatRoomUserByUserID(userID string) (*[]model.ChatRoomUser, error) {
	chatRoomUsers := &[]model.ChatRoomUser{}
	cursor, err := r.db.Collection(ChatRoomUserCollection).Find(context.TODO(), bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	err = cursor.All(context.TODO(), chatRoomUsers)
	if err != nil {
		return nil, err
	}
	return chatRoomUsers, nil
}
