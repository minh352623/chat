package repo

import (
	"context"
	"ecom/internal/model"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	SubscriberCollection = "subscriber"
)

type ISubscriberRepository interface {
	Create(ctx context.Context, userRecommendation model.Subscriber) (model.Subscriber, error)
	FindByID(ctx context.Context, id string) (model.Subscriber, error)
	FindByUserID(ctx context.Context, userID string) (model.Subscriber, error)
	Update(ctx context.Context, id string, update model.UpdateSubscriberArgs) (model.Subscriber, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters model.SubscriberFilters, pagination model.SubscriberPaginationParams) ([]model.Subscriber, int64, error)
	GetStats(ctx context.Context, filters model.SubscriberFilters) (model.SubscriberStatistic, error)
}

type subscriberRepositoryImpl struct {
	db         *mongo.Database
	collection *mongo.Collection
}

func NewSubscriberRepositoryImpl(db *mongo.Database) ISubscriberRepository {
	return &subscriberRepositoryImpl{
		db:         db,
		collection: db.Collection(SubscriberCollection),
	}
}

func (r *subscriberRepositoryImpl) Create(ctx context.Context, userRecommendation model.Subscriber) (model.Subscriber, error) {
	userRecommendation.ID = bson.NewObjectID()
	userRecommendation.CreatedAt = time.Now()
	userRecommendation.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, userRecommendation)
	if err != nil {
		slog.Error("failed to create user recommendation",
			"error", err,
			"user_id", userRecommendation.UserID)
		return model.Subscriber{}, err
	}

	return userRecommendation, nil
}

func (r *subscriberRepositoryImpl) FindByID(ctx context.Context, id string) (model.Subscriber, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return model.Subscriber{}, errors.New("invalid ID format")
	}

	var result model.Subscriber
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result)
	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return model.Subscriber{}, errors.New("user recommendation not found")
		}
		slog.Error("failed to find user recommendation by ID",
			"error", err,
			"id", id)
		return model.Subscriber{}, err
	}

	return result, nil
}

func (r *subscriberRepositoryImpl) FindByUserID(ctx context.Context, userID string) (model.Subscriber, error) {
	var result model.Subscriber
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&result)
	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return model.Subscriber{}, errors.New("user recommendation not found")
		}
		slog.Error("failed to find user recommendation by user ID",
			"error", err,
			"user_id", userID)
		return model.Subscriber{}, err
	}

	return result, nil
}

func (r *subscriberRepositoryImpl) Update(ctx context.Context, id string, updateArgs model.UpdateSubscriberArgs) (model.Subscriber, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return model.Subscriber{}, errors.New("invalid ID format")
	}

	updateDoc := bson.M{"updated_at": time.Now()}

	if updateArgs.Age != nil {
		updateDoc["age"] = *updateArgs.Age
	}
	if updateArgs.Gender != nil {
		updateDoc["gender"] = *updateArgs.Gender
	}
	if updateArgs.Language != nil {
		updateDoc["language"] = *updateArgs.Language
	}
	if updateArgs.AvgDailyWatchTimeMs != nil {
		updateDoc["avg_daily_watch_time_ms"] = *updateArgs.AvgDailyWatchTimeMs
	}
	if updateArgs.DeviceType != nil {
		updateDoc["device_type"] = *updateArgs.DeviceType
	}
	if updateArgs.PreferredCreators != nil {
		updateDoc["preferred_creators"] = *updateArgs.PreferredCreators
	}
	if updateArgs.Region != nil {
		updateDoc["region"] = *updateArgs.Region
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateDoc}

	var result model.Subscriber
	err = r.collection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&result)
	if err != nil {
		if errors.Is(mongo.ErrNoDocuments, err) {
			return model.Subscriber{}, errors.New("user recommendation not found")
		}
		slog.Error("failed to updateArgs user recommendation",
			"error", err,
			"id", id)
		return model.Subscriber{}, err
	}

	return result, nil
}

func (r *subscriberRepositoryImpl) Delete(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID format")
	}

	filter := bson.M{"_id": objectID}
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		slog.Error("failed to delete user recommendation",
			"error", err,
			"id", id)
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("user recommendation not found")
	}

	return nil
}

func (r *subscriberRepositoryImpl) List(ctx context.Context, filters model.SubscriberFilters, pagination model.SubscriberPaginationParams) ([]model.Subscriber, int64, error) {
	// Build filter
	filter := bson.M{}

	if filters.UserID != nil && *filters.UserID != "" {
		filter["user_id"] = *filters.UserID
	}
	if filters.Gender != nil && *filters.Gender != "" {
		filter["gender"] = *filters.Gender
	}
	if filters.Language != nil && *filters.Language != "" {
		filter["language"] = *filters.Language
	}
	if filters.Region != nil && *filters.Region != "" {
		filter["region"] = *filters.Region
	}
	if filters.DeviceType != nil && *filters.DeviceType != "" {
		filter["device_type"] = *filters.DeviceType
	}

	// Age range filter
	if filters.AgeRange.Min != nil || filters.AgeRange.Max != nil {
		ageFilter := bson.M{}
		if filters.AgeRange.Min != nil {
			ageFilter["$gte"] = *filters.AgeRange.Min
		}
		if filters.AgeRange.Max != nil {
			ageFilter["$lte"] = *filters.AgeRange.Max
		}
		filter["age"] = ageFilter
	}

	// Set default pagination values
	page := int64(1)
	limit := int64(10)
	if pagination.Page != nil {
		page = *pagination.Page
	}
	if pagination.Limit != nil {
		limit = *pagination.Limit
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Build options
	findOptions := options.Find()
	findOptions.SetSkip(skip)
	findOptions.SetLimit(limit)

	// Set sorting
	sortBy := "created_at"
	sortDir := -1 // descending by default
	if pagination.SortBy != nil && *pagination.SortBy != "" {
		sortBy = *pagination.SortBy
	}
	if pagination.SortDir != nil && *pagination.SortDir == "asc" {
		sortDir = 1
	}
	findOptions.SetSort(bson.M{sortBy: sortDir})

	// Execute query
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		slog.Error("failed to list user recommendations",
			"error", err,
			"filter", filter)
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var results []model.Subscriber
	if err = cursor.All(ctx, &results); err != nil {
		slog.Error("failed to decode user recommendations",
			"error", err)
		return nil, 0, err
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		slog.Error("failed to count user recommendations",
			"error", err)
		return nil, 0, err
	}

	return results, total, nil
}

func (r *subscriberRepositoryImpl) GetStats(ctx context.Context, filters model.SubscriberFilters) (model.SubscriberStatistic, error) {
	// Build filter
	filter := bson.M{}

	if filters.UserID != nil && *filters.UserID != "" {
		filter["user_id"] = *filters.UserID
	}
	if filters.Gender != nil && *filters.Gender != "" {
		filter["gender"] = *filters.Gender
	}
	if filters.Language != nil && *filters.Language != "" {
		filter["language"] = *filters.Language
	}
	if filters.Region != nil && *filters.Region != "" {
		filter["region"] = *filters.Region
	}
	if filters.DeviceType != nil && *filters.DeviceType != "" {
		filter["device_type"] = *filters.DeviceType
	}

	// Age range filter
	if filters.AgeRange.Min != nil || filters.AgeRange.Max != nil {
		ageFilter := bson.M{}
		if filters.AgeRange.Min != nil {
			ageFilter["$gte"] = *filters.AgeRange.Min
		}
		if filters.AgeRange.Max != nil {
			ageFilter["$lte"] = *filters.AgeRange.Max
		}
		filter["age"] = ageFilter
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		slog.Error("failed to count user recommendations for stats",
			"error", err)
		return model.SubscriberStatistic{}, err
	}

	// Initialize stats
	stats := model.SubscriberStatistic{
		TotalUsers:             total,
		LastUpdated:            time.Now(),
		GenderDistribution:     make(map[string]int64),
		LanguageDistribution:   make(map[string]int64),
		RegionDistribution:     make(map[string]int64),
		DeviceTypeDistribution: make(map[string]int64),
	}

	if total == 0 {
		return stats, nil
	}

	// Gender distribution
	genderPipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":   "$gender",
			"count": bson.M{"$sum": 1},
		}},
	}

	genderCursor, err := r.collection.Aggregate(ctx, genderPipeline)
	if err == nil {
		defer genderCursor.Close(ctx)
		var genderResults []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		genderCursor.All(ctx, &genderResults)
		for _, result := range genderResults {
			stats.GenderDistribution[result.ID] = result.Count
		}
	}

	// Language distribution
	languagePipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":   "$language",
			"count": bson.M{"$sum": 1},
		}},
	}

	languageCursor, err := r.collection.Aggregate(ctx, languagePipeline)
	if err == nil {
		defer languageCursor.Close(ctx)
		var languageResults []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		languageCursor.All(ctx, &languageResults)
		for _, result := range languageResults {
			stats.LanguageDistribution[result.ID] = result.Count
		}
	}

	// Region distribution
	regionPipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":   "$region",
			"count": bson.M{"$sum": 1},
		}},
	}

	regionCursor, err := r.collection.Aggregate(ctx, regionPipeline)
	if err == nil {
		defer regionCursor.Close(ctx)
		var regionResults []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		regionCursor.All(ctx, &regionResults)
		for _, result := range regionResults {
			stats.RegionDistribution[result.ID] = result.Count
		}
	}

	// Device type distribution
	devicePipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":   "$device_type",
			"count": bson.M{"$sum": 1},
		}},
	}

	deviceCursor, err := r.collection.Aggregate(ctx, devicePipeline)
	if err == nil {
		defer deviceCursor.Close(ctx)
		var deviceResults []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		deviceCursor.All(ctx, &deviceResults)
		for _, result := range deviceResults {
			stats.DeviceTypeDistribution[result.ID] = result.Count
		}
	}

	// Average age and watch time
	avgPipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":                     nil,
			"avg_age":                 bson.M{"$avg": "$age"},
			"avg_daily_watch_time_ms": bson.M{"$avg": "$avg_daily_watch_time_ms"},
		}},
	}

	avgCursor, err := r.collection.Aggregate(ctx, avgPipeline)
	if err == nil {
		defer avgCursor.Close(ctx)
		var avgResults []struct {
			AvgAge              float64 `bson:"avg_age"`
			AvgDailyWatchTimeMs float64 `bson:"avg_daily_watch_time_ms"`
		}
		avgCursor.All(ctx, &avgResults)
		if len(avgResults) > 0 {
			stats.AvgAge = avgResults[0].AvgAge
			stats.AvgDailyWatchTime = avgResults[0].AvgDailyWatchTimeMs
		}
	}

	// Top preferred creators
	creatorsPipeline := []bson.M{
		{"$match": filter},
		{"$unwind": "$preferred_creators"},
		{"$group": bson.M{
			"_id":   "$preferred_creators",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": 10},
	}

	creatorsCursor, err := r.collection.Aggregate(ctx, creatorsPipeline)
	if err == nil {
		defer creatorsCursor.Close(ctx)
		var creatorsResults []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		creatorsCursor.All(ctx, &creatorsResults)
		for _, result := range creatorsResults {
			stats.TopPreferredCreators = append(stats.TopPreferredCreators, result.ID)
		}
	}

	return stats, nil
}
