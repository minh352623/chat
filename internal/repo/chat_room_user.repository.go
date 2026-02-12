package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

var ChatRoomUserCollection = "chat_room_users"

type IChatRoomUserRepository interface {
	CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error
	CreateChatRoomUserWithRole(roomID, userID, apiKey string, role, status int) error
	UpdateMessageNewCount(roomID string, userID string, messageNewCount int, apiKey string) error
	GetNumberOfMessageNew(roomID string, userID string, apiKey string) (int, error)
	GetChatRoomUserByRoomIDAndUserID(roomID string, userID string, apiKey string, status *int) (*model.ChatRoomUser, error)
	GetChatRoomUserByUserID(userID string, onlyUnread bool, apiKey string) (*[]model.ChatRoomUser, error)
	GetMembersByRoomID(roomID string, key string, statusFilter *int) ([]*model.ChatRoomUser, error)
	GetPendingMembers(roomID string, apiKey string) ([]*model.ChatRoomUser, error)
	UpdateMemberStatus(roomID, userID string, status int, apiKey string) error
	RemoveMember(roomID, userID string, apiKey string) error
	UpdateMemberRole(roomID, userID string, role int, apiKey string) error
	GetMemberRole(roomID, userID string, apiKey string) (int, error)
	GetMemberStatus(roomID, userID string, apiKey string) (int, error)
	DeleteMember(roomID, userID string, apiKey string) error
}

type chatRoomUserRepository struct {
	db *mongo.Database
}

func NewChatRoomUserRepository(db *mongo.Database) IChatRoomUserRepository {
	return &chatRoomUserRepository{db: db}
}

func (r *chatRoomUserRepository) RemoveMember(roomID, userID string, apiKey string) error {
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	_, err := r.db.Collection(ChatRoomUserCollection).DeleteOne(context.TODO(), filter)
	return err
}

func (r *chatRoomUserRepository) CreateChatRoomUser(chatRoomUser *model.ChatRoomUser) error {
	_, err := r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), chatRoomUser)
	return err
}

func (r *chatRoomUserRepository) CreateChatRoomUserWithRole(roomID, userID, apiKey string, role, status int) error {
	chatRoomUser := &model.ChatRoomUser{
		ID:              uuid.New().String(),
		ChatRoomID:      roomID,
		UserID:          userID,
		ApiKey:          apiKey,
		Role:            role,
		Status:          status,
		MessageNewCount: 0,
		JoinedAt:        time.Now(),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	_, err := r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), chatRoomUser)
	return err
}

func (r *chatRoomUserRepository) UpdateMessageNewCount(roomID string, userID string, messageNewCount int, apiKey string) error {
	// check exits then update if not then create
	exists, err := r.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey, nil)
	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	if exists != nil {
		_, err = r.db.Collection(ChatRoomUserCollection).UpdateOne(context.TODO(), filter, bson.M{"$set": bson.M{"message_new_count": messageNewCount, "updated_at": time.Now()}})
		return err
	}
	_, err = r.db.Collection(ChatRoomUserCollection).InsertOne(context.TODO(), &model.ChatRoomUser{
		ID:              uuid.New().String(),
		ChatRoomID:      roomID,
		UserID:          userID,
		ApiKey:          apiKey,
		Role:            model.RoleMember,
		Status:          model.StatusActive,
		MessageNewCount: messageNewCount,
		JoinedAt:        time.Now(),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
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

func (r *chatRoomUserRepository) GetChatRoomUserByRoomIDAndUserID(roomID string, userID string, apiKey string, status *int) (*model.ChatRoomUser, error) {
	chatRoomUser := &model.ChatRoomUser{}
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	if status != nil {
		filter["status"] = *status
	}
	err := r.db.Collection(ChatRoomUserCollection).FindOne(context.TODO(), filter).Decode(chatRoomUser)
	if err != nil {
		return nil, err
	}
	return chatRoomUser, nil
}

func (r *chatRoomUserRepository) GetChatRoomUserByUserID(userID string, onlyUnread bool, apiKey string) (*[]model.ChatRoomUser, error) {
	chatRoomUsers := &[]model.ChatRoomUser{}
	filter := bson.M{"user_id": userID, "status": model.StatusActive}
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

func (r *chatRoomUserRepository) GetMembersByRoomID(roomID string, apiKey string, statusFilter *int) ([]*model.ChatRoomUser, error) {
	members := []*model.ChatRoomUser{}
	filter := bson.M{"chat_room_id": roomID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	if statusFilter != nil {
		filter["status"] = *statusFilter
	}
	global.Logger.Info("filter", zap.Any("filter", filter))
	opts := options.Find().SetSort(bson.D{{Key: "role", Value: -1}, {Key: "joined_at", Value: 1}}) // Owner first, then by join time
	cursor, err := r.db.Collection(ChatRoomUserCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &members); err != nil {
		return nil, err
	}
	global.Logger.Info("members", zap.Any("members", members))
	return members, nil
}

func (r *chatRoomUserRepository) GetPendingMembers(roomID string, apiKey string) ([]*model.ChatRoomUser, error) {
	status := model.StatusPending
	return r.GetMembersByRoomID(roomID, apiKey, &status)
}

func (r *chatRoomUserRepository) UpdateMemberStatus(roomID, userID string, status int, apiKey string) error {
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}

	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}
	if status == model.StatusActive {
		update["$set"].(bson.M)["joined_at"] = time.Now()
	}

	_, err := r.db.Collection(ChatRoomUserCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomUserRepository) UpdateMemberRole(roomID, userID string, role int, apiKey string) error {
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}

	update := bson.M{
		"$set": bson.M{
			"role":       role,
			"updated_at": time.Now(),
		},
	}
	_, err := r.db.Collection(ChatRoomUserCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomUserRepository) GetMemberRole(roomID, userID string, apiKey string) (int, error) {
	member, err := r.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey, nil)
	if err != nil {
		return -1, err
	}
	return member.Role, nil
}

func (r *chatRoomUserRepository) GetMemberStatus(roomID, userID string, apiKey string) (int, error) {
	member, err := r.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey, nil)
	if err != nil {
		return -1, err
	}
	return member.Status, nil
}

func (r *chatRoomUserRepository) DeleteMember(roomID, userID string, apiKey string) error {
	filter := bson.M{"chat_room_id": roomID, "user_id": userID}
	if apiKey != "" {
		filter["api_key"] = apiKey
	}
	_, err := r.db.Collection(ChatRoomUserCollection).DeleteOne(context.TODO(), filter)
	return err
}
