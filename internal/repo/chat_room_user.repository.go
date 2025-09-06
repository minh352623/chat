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
	UpdateMessageNewCount(roomID string, userID string, messageNewCount int) error
	GetNumberOfMessageNew(roomID string, userID string) (int, error)
	GetChatRoomUserByRoomIDAndUserID(roomID string, userID string) (*model.ChatRoomUser, error)
	GetChatRoomUserByUserID(userID string, onlyUnread bool) (*[]model.ChatRoomUser, error)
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

func (r *chatRoomUserRepository) UpdateMessageNewCount(roomID string, userID string, messageNewCount int) error {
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
		ID:              uuid.New().String(),
		ChatRoomID:      roomID,
		UserID:          userID,
		MessageNewCount: messageNewCount,
	})
	return err
}

func (r *chatRoomUserRepository) GetNumberOfMessageNew(roomID string, userID string) (int, error) {
	chatRoomUser := &model.ChatRoomUser{}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), bson.M{"chat_room_id": roomID, "user_id": userID}).Decode(chatRoomUser)
	if err != nil {
		return 0, err
	}
	return chatRoomUser.MessageNewCount, nil
}

func (r *chatRoomUserRepository) GetChatRoomUserByRoomIDAndUserID(roomID string, userID string) (*model.ChatRoomUser, error) {
	chatRoomUser := &model.ChatRoomUser{}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), bson.M{"chat_room_id": roomID, "user_id": userID}).Decode(chatRoomUser)
	if err != nil {
		return nil, err
	}
	return chatRoomUser, nil
}

func (r *chatRoomUserRepository) GetChatRoomUserByUserID(userID string, onlyUnread bool) (*[]model.ChatRoomUser, error) {
	chatRoomUsers := &[]model.ChatRoomUser{}
	// if onlyUnread is true, then filter message_new_count > 0
	filter := bson.M{"user_id": userID}
	if onlyUnread {
		filter["message_new_count"] = bson.M{"$gt": 0}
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
