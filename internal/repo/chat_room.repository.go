package repo

import (
	"context"
	"ecom/internal/model"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	ChatRoomCollection = "chat_rooms"
)

type IChatRoomRepository interface {
	CreateChatRoomOneToOne(chatRoom *model.ChatRoom) (*model.ChatRoom, error)
	GetChatRoomByID(id string) (*model.ChatRoom, error)
	GetChatRoomByParticipants(participants []string, apiKey string) (*[]model.ChatRoom, error)
	GetChatRoomsByIds(ids []string) (*[]model.ChatRoom, error)
	UpdateTimeUpdatedAtChatRoom(id string) error
}

type chatRoomRepository struct {
	db *mongo.Database
}

func NewChatRoomRepository(db *mongo.Database) IChatRoomRepository {
	return &chatRoomRepository{db: db}
}

func (r *chatRoomRepository) CreateChatRoomOneToOne(chatRoom *model.ChatRoom) (*model.ChatRoom, error) {
	room, err := r.GetChatRoomByParticipants(chatRoom.Participants, chatRoom.ApiKey)
	if err != nil {
		return nil, err
	}
	if len(*room) > 0 {
		return &(*room)[0], nil
	}
	_, err = r.db.Collection(ChatRoomCollection).InsertOne(context.TODO(), chatRoom)
	if err != nil {
		return nil, err
	}
	return chatRoom, nil
}

func (r *chatRoomRepository) GetChatRoomByID(id string) (*model.ChatRoom, error) {
	chatRoom := &model.ChatRoom{}
	err := r.db.Collection(ChatRoomCollection).FindOne(context.TODO(), bson.M{"_id": id}).Decode(chatRoom)
	return chatRoom, err
}

func (r *chatRoomRepository) GetChatRoomByParticipants(participants []string, apiKey string) (*[]model.ChatRoom, error) {
	chatRooms := &[]model.ChatRoom{}
	// order by updated_at desc
	filter := bson.M{
		"participants": bson.M{"$all": participants},
	}
	// Add api_key filter if provided
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	fmt.Println(filter)
	opts := options.Find().SetSort(bson.M{"updated_at": -1})
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	cursor.All(context.TODO(), chatRooms)
	return chatRooms, err
}

func (r *chatRoomRepository) GetChatRoomsByIds(ids []string) (*[]model.ChatRoom, error) {
	chatRooms := &[]model.ChatRoom{}
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), bson.M{"_id": bson.M{"$in": ids}}, options.Find().SetSort(bson.M{"updated_at": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	cursor.All(context.TODO(), chatRooms)
	return chatRooms, err
}

func (r *chatRoomRepository) UpdateTimeUpdatedAtChatRoom(id string) error {
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), bson.M{"_id": id}, bson.M{"$set": bson.M{"updated_at": time.Now()}})
	return err
}
