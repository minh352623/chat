package repo

import (
	"context"
	"time"

	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const userProfileCollection = "user_profiles"

type IUserProfileRepository interface {
	Create(ctx context.Context, profile *model.UserProfile) error
	GetByUserID(ctx context.Context, userID, apiKey string) (*model.UserProfile, error)
	AddSearchKeyword(ctx context.Context, userID, apiKey, keyword string) error
	GetSearchKeywords(ctx context.Context, userID, apiKey string) ([]string, error)
	IncrementSearchCount(ctx context.Context, userID, apiKey string) error
	GetUsersByAPIKey(ctx context.Context, apiKey string) ([]model.UserProfile, error)
}

type userProfileRepository struct {
	db *mongo.Database
}

func NewUserProfileRepository(db *mongo.Database) IUserProfileRepository {
	return &userProfileRepository{db: db}
}

func (r *userProfileRepository) Create(ctx context.Context, profile *model.UserProfile) error {
	now := time.Now()
	profile.CreatedAt = now
	profile.UpdatedAt = now

	result, err := r.db.Collection(userProfileCollection).InsertOne(ctx, profile)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		profile.ID = oid
	}

	return nil
}

func (r *userProfileRepository) GetByUserID(ctx context.Context, userID, apiKey string) (*model.UserProfile, error) {
	var profile model.UserProfile
	err := r.db.Collection(userProfileCollection).FindOne(ctx, bson.M{
		"user_id": userID,
		"api_key": apiKey,
	}).Decode(&profile)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &profile, nil
}

func (r *userProfileRepository) AddSearchKeyword(ctx context.Context, userID, apiKey, keyword string) error {
	opts := options.UpdateOne().SetUpsert(true)

	query := bson.M{
		"user_id": userID,
		"api_key": apiKey,
	}

	update := bson.M{
		"$addToSet": bson.M{
			"search_keywords": keyword,
		},
		"$set": bson.M{
			"updated_at":       time.Now(),
			"last_searched_at": time.Now(),
		},
		"$setOnInsert": bson.M{
			"created_at": time.Now(),
		},
	}

	_, err := r.db.Collection(userProfileCollection).UpdateOne(ctx, query, update, opts)
	return err
}

func (r *userProfileRepository) GetSearchKeywords(ctx context.Context, userID, apiKey string) ([]string, error) {
	var profile model.UserProfile
	err := r.db.Collection(userProfileCollection).FindOne(ctx, bson.M{
		"user_id": userID,
		"api_key": apiKey,
	}).Decode(&profile)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []string{}, nil
		}
		return nil, err
	}

	return profile.SearchKeywords, nil
}

func (r *userProfileRepository) IncrementSearchCount(ctx context.Context, userID, apiKey string) error {
	_, err := r.db.Collection(userProfileCollection).UpdateOne(ctx,
		bson.M{
			"user_id": userID,
			"api_key": apiKey,
		},
		bson.M{
			"$inc": bson.M{
				"total_searches": 1,
			},
			"$set": bson.M{
				"updated_at":       time.Now(),
				"last_searched_at": time.Now(),
			},
		},
	)

	return err
}

func (r *userProfileRepository) GetUsersByAPIKey(ctx context.Context, apiKey string) ([]model.UserProfile, error) {
	cursor, err := r.db.Collection(userProfileCollection).Find(ctx, bson.M{
		"api_key": apiKey,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var profiles []model.UserProfile
	if err := cursor.All(ctx, &profiles); err != nil {
		return nil, err
	}

	return profiles, nil
}
