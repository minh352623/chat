package repo

import (
	"context"
	"ecom/internal/model"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var ChatRoomInviteCollection = "chat_room_invites"

type IChatRoomInviteRepository interface {
	Create(invite *model.ChatRoomInvite) (*model.ChatRoomInvite, error)
	GetByCode(code string) (*model.ChatRoomInvite, error)
	GetByRoomID(roomID string) ([]*model.ChatRoomInvite, error)
	IncrementUsedCount(code string) error
	Disable(code string) error
	DeleteByRoomID(roomID string) error
}

type chatRoomInviteRepository struct {
	db *mongo.Database
}

func NewChatRoomInviteRepository(db *mongo.Database) IChatRoomInviteRepository {
	return &chatRoomInviteRepository{db: db}
}

func (r *chatRoomInviteRepository) Create(invite *model.ChatRoomInvite) (*model.ChatRoomInvite, error) {
	if invite.ID == "" {
		invite.ID = uuid.New().String()
	}
	if invite.InviteCode == "" {
		invite.InviteCode = uuid.New().String()[:8] // Short code for easier sharing
	}
	invite.CreatedAt = time.Now()
	invite.UsedCount = 0
	invite.Status = model.InviteStatusActive

	_, err := r.db.Collection(ChatRoomInviteCollection).InsertOne(context.TODO(), invite)
	if err != nil {
		return nil, err
	}
	return invite, nil
}

func (r *chatRoomInviteRepository) GetByCode(code string) (*model.ChatRoomInvite, error) {
	invite := &model.ChatRoomInvite{}
	filter := bson.M{
		"invite_code": code,
		"status":      model.InviteStatusActive,
	}
	err := r.db.Collection(ChatRoomInviteCollection).FindOne(context.TODO(), filter).Decode(invite)
	if err != nil {
		return nil, err
	}

	// Check if expired
	if invite.ExpiresAt != nil && invite.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("invite link has expired")
	}

	// Check if max uses reached
	if invite.MaxUses > 0 && invite.UsedCount >= invite.MaxUses {
		return nil, errors.New("invite link has reached maximum uses")
	}

	return invite, nil
}

func (r *chatRoomInviteRepository) GetByRoomID(roomID string) ([]*model.ChatRoomInvite, error) {
	invites := []*model.ChatRoomInvite{}
	filter := bson.M{"room_id": roomID}
	opts := options.Find().SetSort(bson.M{"created_at": -1})

	cursor, err := r.db.Collection(ChatRoomInviteCollection).Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &invites); err != nil {
		return nil, err
	}
	return invites, nil
}

func (r *chatRoomInviteRepository) IncrementUsedCount(code string) error {
	filter := bson.M{"invite_code": code}
	update := bson.M{"$inc": bson.M{"used_count": 1}}
	_, err := r.db.Collection(ChatRoomInviteCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomInviteRepository) Disable(code string) error {
	filter := bson.M{"invite_code": code}
	update := bson.M{"$set": bson.M{"status": model.InviteStatusDisabled}}
	_, err := r.db.Collection(ChatRoomInviteCollection).UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *chatRoomInviteRepository) DeleteByRoomID(roomID string) error {
	_, err := r.db.Collection(ChatRoomInviteCollection).DeleteMany(context.TODO(), bson.M{"room_id": roomID})
	return err
}
