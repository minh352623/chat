package repo

import (
	"context"
	"ecom/internal/model"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ChatRoomCollection = "chat_rooms"
)

type ChatRoomRepository struct {
	db *mongo.Database
}

type IChatRoomRepository interface {
	CreateChatRoom(chatRoom *model.ChatRoom) error
	GetChatRoomByID(id string) (*model.ChatRoom, error)
	GetChatRoomByParticipants(participants []string) (*[]model.ChatRoom, error)
}

func NewChatRoomRepository(db *mongo.Database) IChatRoomRepository {
	return &ChatRoomRepository{db: db}
}

func (r *ChatRoomRepository) CreateChatRoom(chatRoom *model.ChatRoom) error {
	_, err := r.db.Collection(ChatRoomCollection).InsertOne(context.TODO(), chatRoom)
	return err
}

func (r *ChatRoomRepository) GetChatRoomByID(id string) (*model.ChatRoom, error) {
	chatRoom := &model.ChatRoom{}
	err := r.db.Collection(ChatRoomCollection).FindOne(context.TODO(), bson.M{"_id": id}).Decode(chatRoom)
	return chatRoom, err
}

func (r *ChatRoomRepository) GetChatRoomByParticipants(participants []string) (*[]model.ChatRoom, error) {
	chatRooms := &[]model.ChatRoom{}
	filter := bson.M{
		"participants": bson.M{"$all": participants},
	}
	fmt.Println(filter)
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	cursor.All(context.TODO(), chatRooms)
	return chatRooms, err
}
