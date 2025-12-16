package repo

import (
	"context"
	"ecom/pkg/pagination"
	"errors"
	"time"

	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const keywordStatsCollection = "keyword_stats"

type IKeywordStatsRepository interface {
	Create(ctx context.Context, stats *model.KeywordStats) error
	GetByKeywordAndAPIKey(ctx context.Context, keyword, apiKey string) (*model.KeywordStats, error)
	UpdateOrCreate(ctx context.Context, keyword, apiKey string, increment int64) error
	GetTopKeywordsByAPIKey(ctx context.Context, apiKey string, cursor *pagination.CursorInfo, limit int64) ([]model.KeywordStats, error)
	IncrementSearchCount(ctx context.Context, keyword, apiKey string) error
	GetKeywordsByFrequency(ctx context.Context, apiKey string, minCount int64) ([]model.KeywordStats, error)
}

type keywordStatsRepository struct {
	db *mongo.Database
}

func NewKeywordStatsRepository(db *mongo.Database) IKeywordStatsRepository {
	return &keywordStatsRepository{db: db}
}

func (r *keywordStatsRepository) Create(ctx context.Context, stats *model.KeywordStats) error {
	now := time.Now()
	stats.CreatedAt = now
	stats.UpdatedAt = now

	result, err := r.db.Collection(keywordStatsCollection).InsertOne(ctx, stats)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		stats.ID = oid
	}

	return nil
}

func (r *keywordStatsRepository) GetByKeywordAndAPIKey(ctx context.Context, keyword, apiKey string) (*model.KeywordStats, error) {
	var stats model.KeywordStats
	err := r.db.Collection(keywordStatsCollection).FindOne(ctx, bson.M{
		"keyword": bson.M{"$regex": keyword, "$options": "i"},
		"api_key": apiKey,
	}).Decode(&stats)

	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return nil, nil
		}
		return nil, err
	}

	return &stats, nil
}

func (r *keywordStatsRepository) UpdateOrCreate(ctx context.Context, keyword, apiKey string, increment int64) error {
	opts := options.UpdateOne().SetUpsert(true)
	_, err := r.db.Collection(keywordStatsCollection).UpdateOne(ctx,
		bson.M{
			"keyword": keyword,
			"api_key": apiKey,
		},
		bson.M{
			"$inc": bson.M{
				"total_searches": increment,
			},
			"$set": bson.M{
				"updated_at":       time.Now(),
				"last_searched_at": time.Now(),
			},
			"$setOnInsert": bson.M{
				"created_at": time.Now(),
			},
		},
		opts,
	)

	return err
}

func (r *keywordStatsRepository) GetTopKeywordsByAPIKey(ctx context.Context, apiKey string, cursor *pagination.CursorInfo, limit int64) ([]model.KeywordStats, error) {
	filter := bson.M{"api_key": apiKey}
	if cursor != nil && !cursor.ID.IsZero() && !cursor.CreatedAt.IsZero() {
		filter = pagination.BuildCursorFilter(cursor, filter)
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "total_searches", Value: -1}, {Key: "_id", Value: 1}}).
		SetLimit(limit)

	cursorAll, err := r.db.Collection(keywordStatsCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursorAll.Close(ctx)

	var results []model.KeywordStats
	if err := cursorAll.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *keywordStatsRepository) IncrementSearchCount(ctx context.Context, keyword, apiKey string) error {
	_, err := r.db.Collection(keywordStatsCollection).UpdateOne(ctx,
		bson.M{
			"keyword": keyword,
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

func (r *keywordStatsRepository) GetKeywordsByFrequency(ctx context.Context, apiKey string, minCount int64) ([]model.KeywordStats, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "total_searches", Value: -1}})

	cursor, err := r.db.Collection(keywordStatsCollection).Find(ctx,
		bson.M{
			"api_key":        apiKey,
			"total_searches": bson.M{"$gte": minCount},
		},
		opts,
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.KeywordStats
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
