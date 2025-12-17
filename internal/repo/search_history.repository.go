package repo

import (
	"context"
	"strings"
	"time"

	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const searchHistoryCollection = "search_history"

type ISearchHistoryRepository interface {
	Create(ctx context.Context, history *model.SearchHistory) error
	List(ctx context.Context, filter model.SearchHistoryFilter, extraFilter *bson.M) ([]model.SearchHistory, int64, error)
	TotalSearchHistory(ctx context.Context, apiKey string) (int64, error)
	DeleteByID(ctx context.Context, id string, userID string) error
	DeleteAllForUser(ctx context.Context, userID string) error
	GetSearchHistoryByID(ctx context.Context, id string) (model.SearchHistory, error)
}

type searchHistoryRepository struct {
	db *mongo.Database
}

func NewSearchHistoryRepository(db *mongo.Database) ISearchHistoryRepository {
	return &searchHistoryRepository{db: db}
}

func (r *searchHistoryRepository) TotalSearchHistory(ctx context.Context, apiKey string) (int64, error) {
	query := bson.M{
		"api_key": apiKey,
	}

	total, err := r.db.Collection(searchHistoryCollection).CountDocuments(ctx, query)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *searchHistoryRepository) Create(ctx context.Context, history *model.SearchHistory) error {
	trimmedQuery := strings.TrimSpace(history.Query)
	if trimmedQuery == "" {
		return nil
	}

	existing, err := r.db.Collection(searchHistoryCollection).CountDocuments(ctx, bson.M{
		"user_id": history.UserID,
		"query":   trimmedQuery,
	})
	if err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	now := time.Now()
	history.CreatedAt = now
	history.UpdatedAt = now

	_, err = r.db.Collection(searchHistoryCollection).InsertOne(ctx, history)
	if err != nil {
		return err
	}

	return nil
}

func (r *searchHistoryRepository) List(ctx context.Context, filter model.SearchHistoryFilter, extraFilter *bson.M) ([]model.SearchHistory, int64, error) {
	query := bson.M{"user_id": filter.UserID}

	if filter.SearchType != nil {
		query["search_type"] = *filter.SearchType
	}

	if filter.FromDate != nil {
		query["created_at"] = bson.M{"$gte": filter.FromDate}
	}

	if filter.ToDate != nil {
		if query["created_at"] == nil {
			query["created_at"] = bson.M{"$lte": filter.ToDate}
		} else {
			query["created_at"].(bson.M)["$lte"] = filter.ToDate
		}
	}

	total, err := r.db.Collection(searchHistoryCollection).CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{"created_at", -1}})

	if filter.Limit > 0 {
		opts.SetLimit(filter.Limit)
	}
	if filter.Offset > 0 {
		opts.SetSkip(filter.Offset)
	}

	if extraFilter != nil {
		for k, v := range *extraFilter {
			query[k] = v
		}
	}

	cursor, err := r.db.Collection(searchHistoryCollection).Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var results []model.SearchHistory
	if err := cursor.All(ctx, &results); err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

func (r *searchHistoryRepository) DeleteByID(ctx context.Context, id string, userID string) error {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = r.db.Collection(searchHistoryCollection).DeleteOne(ctx, bson.M{
		"_id":     objID,
		"user_id": userID,
	})

	return err
}

func (r *searchHistoryRepository) DeleteAllForUser(ctx context.Context, userID string) error {
	_, err := r.db.Collection(searchHistoryCollection).DeleteMany(ctx, bson.M{
		"user_id": userID,
	})

	return err
}

func (r *searchHistoryRepository) GetSearchHistoryByID(ctx context.Context, id string) (model.SearchHistory, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return model.SearchHistory{}, err
	}

	var result model.SearchHistory
	err = r.db.Collection(searchHistoryCollection).FindOne(ctx, bson.M{
		"_id": objID,
	}).Decode(&result)
	if err != nil {
		return model.SearchHistory{}, err
	}

	return result, nil
}
