package repo

import (
	"context"
	"errors"
	"time"

	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const similarityMatrixCollection = "keyword_similarity_matrix"

type ISimilarityMatrixRepository interface {
	Create(ctx context.Context, matrix *model.KeywordSimilarityMatrix) error
	GetByKeyword(ctx context.Context, keyword, apiKey string) (*model.KeywordSimilarityMatrix, error)
	UpdateOrCreate(ctx context.Context, keyword, apiKey string, neighbors map[string]float64) error
	GetAllByAPIKey(ctx context.Context, apiKey string) ([]model.KeywordSimilarityMatrix, error)
	DeleteByKeyword(ctx context.Context, keyword, apiKey string) error
}

type similarityMatrixRepository struct {
	db *mongo.Database
}

func NewSimilarityMatrixRepository(db *mongo.Database) ISimilarityMatrixRepository {
	return &similarityMatrixRepository{db: db}
}

func (r *similarityMatrixRepository) Create(ctx context.Context, matrix *model.KeywordSimilarityMatrix) error {
	now := time.Now()
	matrix.CreatedAt = now
	matrix.UpdatedAt = now

	result, err := r.db.Collection(similarityMatrixCollection).InsertOne(ctx, matrix)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		matrix.ID = oid
	}

	return nil
}

func (r *similarityMatrixRepository) GetByKeyword(ctx context.Context, keyword, apiKey string) (*model.KeywordSimilarityMatrix, error) {
	var matrix model.KeywordSimilarityMatrix
	err := r.db.Collection(similarityMatrixCollection).FindOne(ctx, bson.M{
		"keyword": bson.M{"$regex": keyword, "$options": "i"},
		"api_key": apiKey,
	}).Decode(&matrix)

	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return nil, nil
		}
		return nil, err
	}

	return &matrix, nil
}

func (r *similarityMatrixRepository) UpdateOrCreate(ctx context.Context, keyword, apiKey string, neighbors map[string]float64) error {
	opts := options.UpdateOne().SetUpsert(true)

	query := bson.M{
		"keyword": keyword,
		"api_key": apiKey,
	}

	update := bson.M{
		"$set": bson.M{
			"neighbors":  neighbors,
			"updated_at": time.Now(),
		},
		"$setOnInsert": bson.M{
			"created_at": time.Now(),
		},
	}

	_, err := r.db.Collection(similarityMatrixCollection).UpdateOne(ctx, query, update, opts)
	return err
}

func (r *similarityMatrixRepository) GetAllByAPIKey(ctx context.Context, apiKey string) ([]model.KeywordSimilarityMatrix, error) {
	cursor, err := r.db.Collection(similarityMatrixCollection).Find(ctx, bson.M{
		"api_key": apiKey,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var matrices []model.KeywordSimilarityMatrix
	if err := cursor.All(ctx, &matrices); err != nil {
		return nil, err
	}

	return matrices, nil
}

func (r *similarityMatrixRepository) DeleteByKeyword(ctx context.Context, keyword, apiKey string) error {
	_, err := r.db.Collection(similarityMatrixCollection).DeleteOne(ctx, bson.M{
		"keyword": keyword,
		"api_key": apiKey,
	})

	return err
}
