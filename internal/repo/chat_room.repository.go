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
	CreateGroupRoom(chatRoom *model.ChatRoom) (*model.ChatRoom, error)
	GetChatRoomByID(ctx context.Context, id string) (*model.ChatRoom, error)
	GetChatRoomByParticipants(participants []string, apiKey string) (*[]model.ChatRoom, error)
	GetChatRoomsByIds(ids []string) (*[]model.ChatRoom, error)
	GetRoomsByOwner(ownerID string, apiKey string) ([]*model.ChatRoom, error)
	UpdateTimeUpdatedAtChatRoom(id string) error
	UpdateRoomSettings(id string, name string, logo string, joinMode int, messagePermission int) error
	AddParticipant(roomID string, userID string) error
	RemoveParticipant(roomID string, userID string) error
	SearchGroupRooms(query string, apiKey string) ([]*model.ChatRoom, error)
	GetRoomsByParticipant(userID string, apiKey string) ([]*model.ChatRoom, error)
	UpdateInviteLink(roomID string, inviteLink string) error
	UpdateRoomStatus(roomID string, status int) error
	UpdateOwner(ctx context.Context, roomID, ownerID string) error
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
	// Only return existing room if it's a direct chat (not group)
	for _, existingRoom := range *room {
		if existingRoom.RoomType == model.RoomTypeDirect && len(existingRoom.Participants) == len(chatRoom.Participants) {
			return &existingRoom, nil
		}
	}

	// Set defaults for 1-1 chat
	chatRoom.RoomType = model.RoomTypeDirect
	chatRoom.JoinMode = model.JoinModeAuto
	chatRoom.MessagePermission = model.MessagePermissionAll

	_, err = r.db.Collection(ChatRoomCollection).InsertOne(context.TODO(), chatRoom)
	if err != nil {
		return nil, err
	}
	return chatRoom, nil
}

func (r *chatRoomRepository) CreateGroupRoom(chatRoom *model.ChatRoom) (*model.ChatRoom, error) {
	chatRoom.RoomType = model.RoomTypeGroup
	chatRoom.CreatedAt = time.Now()
	chatRoom.UpdatedAt = time.Now()
	chatRoom.Status = model.RoomStatusActive

	_, err := r.db.Collection(ChatRoomCollection).InsertOne(context.TODO(), chatRoom)
	if err != nil {
		return nil, err
	}
	return chatRoom, nil
}

func (r *chatRoomRepository) GetChatRoomByID(ctx context.Context, id string) (*model.ChatRoom, error) {
	chatRoom := &model.ChatRoom{}
	err := r.db.Collection(ChatRoomCollection).FindOne(ctx, bson.M{"_id": id}).Decode(chatRoom)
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

func (r *chatRoomRepository) GetRoomsByOwner(ownerID string, apiKey string) ([]*model.ChatRoom, error) {
	chatRooms := []*model.ChatRoom{}
	filter := bson.M{
		"owner_id":  ownerID,
		"room_type": model.RoomTypeGroup,
	}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	opts := options.Find().SetSort(bson.M{"updated_at": -1})
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &chatRooms); err != nil {
		return nil, err
	}
	return chatRooms, nil
}

func (r *chatRoomRepository) UpdateTimeUpdatedAtChatRoom(id string) error {
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), bson.M{"_id": id}, bson.M{"$set": bson.M{"updated_at": time.Now()}})
	return err
}

func (r *chatRoomRepository) UpdateRoomSettings(id string, name string, logo string, joinMode int, messagePermission int) error {
	updateFields := bson.M{
		"join_mode":          joinMode,
		"message_permission": messagePermission,
		"updated_at":         time.Now(),
	}
	if name != "" {
		updateFields["name"] = name
	}
	if logo != "" {
		updateFields["logo"] = logo
	}

	update := bson.M{
		"$set": updateFields,
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), bson.M{"_id": id}, update)
	return err
}

func (r *chatRoomRepository) AddParticipant(roomID string, userID string) error {
	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$addToSet": bson.M{"participants": userID},
		"$set":      bson.M{"updated_at": time.Now()},
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomRepository) RemoveParticipant(roomID string, userID string) error {
	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$pull": bson.M{"participants": userID},
		"$set":  bson.M{"updated_at": time.Now()},
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomRepository) GetRoomsByParticipant(userID string, apiKey string) ([]*model.ChatRoom, error) {
	chatRooms := []*model.ChatRoom{}
	filter := bson.M{
		"room_type":    model.RoomTypeGroup,
		"participants": userID,
		"status":       model.RoomStatusActive,
	}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	opts := options.Find().SetSort(bson.M{"updated_at": -1})
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &chatRooms); err != nil {
		return nil, err
	}
	return chatRooms, nil
}

func (r *chatRoomRepository) SearchGroupRooms(query string, apiKey string) ([]*model.ChatRoom, error) {
	chatRooms := []*model.ChatRoom{}
	filter := bson.M{
		"room_type": model.RoomTypeGroup,
		"name":      bson.M{"$regex": query, "$options": "i"},
		"api_key":   apiKey,
		"status":    model.RoomStatusActive,
	}
	// Limit to 20 results for performance
	opts := options.Find().SetLimit(20).SetSort(bson.M{"updated_at": -1})
	cursor, err := r.db.Collection(ChatRoomCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &chatRooms); err != nil {
		return nil, err
	}
	return chatRooms, nil
}

func (r *chatRoomRepository) UpdateInviteLink(roomID string, inviteLink string) error {
	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$set": bson.M{
			"invite_link": inviteLink,
			"updated_at":  time.Now(),
		},
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), filter, update)
	return err
}
func (r *chatRoomRepository) UpdateRoomStatus(roomID string, status int) error {
	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomRepository) UpdateOwner(ctx context.Context, roomID, ownerID string) error {
	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$set": bson.M{
			"owner_id":   ownerID,
			"updated_at": time.Now(),
		},
	}
	_, err := r.db.Collection(ChatRoomCollection).UpdateOne(ctx, filter, update)
	return err
}
