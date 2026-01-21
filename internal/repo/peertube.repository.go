package repo

import (
	"context"
	"ecom/internal/model"
	redisService "ecom/internal/service/redis"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IPeerTubeUserRepository interface {
	GenerateMappedUserCacheKey(postID string, operation string) string
	Create(ctx context.Context, mapping *model.PeerTubeUserMapping) error
	FindByUserID(ctx context.Context, userID string) (*model.PeerTubeUserMapping, error)
	FindByUsersIDs(ctx context.Context, accountIDs []int) ([]model.PeerTubeUserMapping, error)
	FindByAccountID(ctx context.Context, accountID int) (*model.PeerTubeUserMapping, error)
	ListMappings(ctx context.Context, limit int64, skip int64) ([]model.PeerTubeUserMapping, error)
	Update(ctx context.Context, mapping *model.PeerTubeUserMapping) error
}

type PeerTubeUserRepositoryImpl struct {
	db          *mongo.Database
	redisClient redisService.IRedisService
}

type PeerTubeVideoRepositoryImpl struct {
	db *mongo.Database
}

func NewPeerTubeUserRepository(db *mongo.Database) IPeerTubeUserRepository {
	return &PeerTubeUserRepositoryImpl{db: db, redisClient: redisService.RedisService()}
}

func (p *PeerTubeUserRepositoryImpl) FindByAccountID(ctx context.Context, accountID int) (*model.PeerTubeUserMapping, error) {
	collection := p.db.Collection("peertube_user_mappings")
	var mapping model.PeerTubeUserMapping
	err := collection.FindOne(ctx, bson.M{"account_id": accountID}).Decode(&mapping)
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

func (p *PeerTubeUserRepositoryImpl) FindByUsersIDs(ctx context.Context, accountIDs []int) ([]model.PeerTubeUserMapping, error) {
	collection := p.db.Collection("peertube_user_mappings")
	cursor, err := collection.Find(ctx, bson.M{"account_id": bson.M{"$in": accountIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var mappings []model.PeerTubeUserMapping
	if err := cursor.All(ctx, &mappings); err != nil {
		return nil, err
	}
	return mappings, nil
}

func (p *PeerTubeUserRepositoryImpl) ListMappings(ctx context.Context, limit int64, skip int64) ([]model.PeerTubeUserMapping, error) {
	collection := p.db.Collection("peertube_user_mappings")
	opts := options.Find().SetLimit(limit).SetSkip(skip)
	cursor, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var mappings []model.PeerTubeUserMapping
	if err := cursor.All(ctx, &mappings); err != nil {
		return nil, err
	}
	return mappings, nil
}

func (p *PeerTubeUserRepositoryImpl) Create(ctx context.Context, mapping *model.PeerTubeUserMapping) error {
	if mapping == nil {
		return fmt.Errorf("mapping cannot be nil")
	}

	mapping.CreatedAt = time.Now()
	mapping.UpdatedAt = time.Now()

	collection := p.db.Collection("peertube_user_mappings")
	_, err := collection.InsertOne(ctx, mapping)
	return err
}

func (p *PeerTubeUserRepositoryImpl) GenerateMappedUserCacheKey(postID string, operation string) string {
	return fmt.Sprintf("peertube:%s:%s", postID, operation)
}

func (p *PeerTubeUserRepositoryImpl) FindByUserID(ctx context.Context, userID string) (*model.PeerTubeUserMapping, error) {
	cacheKey := p.GenerateMappedUserCacheKey(userID, "mapped_user")
	cachedToken, err := p.redisClient.Get(ctx, cacheKey)
	var mapping model.PeerTubeUserMapping

	if err == nil && cachedToken != "" {
		if err := json.Unmarshal([]byte(cachedToken), &mapping); err == nil {
			return &mapping, nil
		}
	}

	collection := p.db.Collection("peertube_user_mappings")
	err = collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&mapping)

	if errors.Is(mongo.ErrNoDocuments, err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	mappedUserJSON, _ := json.Marshal(mapping)
	_ = p.redisClient.Set(ctx, cacheKey, string(mappedUserJSON), 0)
	return &mapping, nil
}

func (p *PeerTubeUserRepositoryImpl) Update(ctx context.Context, mapping *model.PeerTubeUserMapping) error {
	collection := p.db.Collection("peertube_user_mappings")
	_, err := collection.UpdateOne(ctx, bson.M{"user_id": mapping.UserID}, bson.M{"$set": mapping})
	return err
}
