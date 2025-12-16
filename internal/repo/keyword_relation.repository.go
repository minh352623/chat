package repo

import (
	"context"
	"time"

	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const keywordRelationCollection = "keyword_relations"

type IKeywordRelationRepository interface {
	Create(ctx context.Context, relation *model.KeywordRelation) error
	GetRelatedKeywords(ctx context.Context, keyword, apiKey string, limit int64) ([]model.KeywordRelation, error)
	UpdateOrCreate(ctx context.Context, keyword1, keyword2, apiKey string, similarity float64) error
	GetBySimilarityScore(ctx context.Context, apiKey string, minScore float64, limit int64) ([]model.KeywordRelation, error)
	DeleteByKeyword(ctx context.Context, keyword, apiKey string) error
}

type keywordRelationRepository struct {
	db *mongo.Database
}

func NewKeywordRelationRepository(db *mongo.Database) IKeywordRelationRepository {
	return &keywordRelationRepository{db: db}
}

func (r *keywordRelationRepository) Create(ctx context.Context, relation *model.KeywordRelation) error {
	now := time.Now()
	relation.CreatedAt = now
	relation.UpdatedAt = now

	result, err := r.db.Collection(keywordRelationCollection).InsertOne(ctx, relation)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		relation.ID = oid
	}

	return nil
}

func (r *keywordRelationRepository) GetRelatedKeywords(ctx context.Context, keyword, apiKey string, limit int64) ([]model.KeywordRelation, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "similarity_score", Value: -1}}).
		SetLimit(limit)

	query := bson.M{
		"$or": []bson.M{
			{"keyword1": bson.M{"$regex": keyword, "$options": "i"}},
			{"keyword2": bson.M{"$regex": keyword, "$options": "i"}},
		},
		"api_key": apiKey,
	}

	cursor, err := r.db.Collection(keywordRelationCollection).Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.KeywordRelation
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *keywordRelationRepository) UpdateOrCreate(ctx context.Context, keyword1, keyword2, apiKey string, similarity float64) error {
	opts := options.UpdateOne().SetUpsert(true)

	query := bson.M{
		"keyword1": keyword1,
		"keyword2": keyword2,
		"api_key":  apiKey,
	}

	update := bson.M{
		"$set": bson.M{
			"similarity_score": similarity,
			"updated_at":       time.Now(),
		},
		"$inc": bson.M{
			"co_occurrences": 1,
		},
		"$setOnInsert": bson.M{
			"created_at": time.Now(),
			"type":       "semantic",
		},
	}

	_, err := r.db.Collection(keywordRelationCollection).UpdateOne(ctx, query, update, opts)
	return err
}

func (r *keywordRelationRepository) GetBySimilarityScore(ctx context.Context, apiKey string, minScore float64, limit int64) ([]model.KeywordRelation, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "similarity_score", Value: -1}}).
		SetLimit(limit)

	query := bson.M{
		"api_key":          apiKey,
		"similarity_score": bson.M{"$gte": minScore},
	}

	cursor, err := r.db.Collection(keywordRelationCollection).Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.KeywordRelation
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *keywordRelationRepository) DeleteByKeyword(ctx context.Context, keyword, apiKey string) error {
	_, err := r.db.Collection(keywordRelationCollection).DeleteMany(ctx, bson.M{
		"$or": []bson.M{
			{"keyword1": keyword},
			{"keyword2": keyword},
		},
		"api_key": apiKey,
	})

	return err
}
