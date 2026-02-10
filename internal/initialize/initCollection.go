package initialize

import (
	"context"
	"ecom/global"
	"log"
	"slices"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// collectionExists kiểm tra xem collection có tồn tại không
func collectionExists(db *mongo.Database, collectionName string) bool {
	collections, err := db.ListCollectionNames(context.TODO(), map[string]interface{}{})
	if err != nil {
		log.Printf("Error listing collections: %v", err)
		return false
	}

	return slices.Contains(collections, collectionName)
}

// createTimeSeriesCollection tạo time series collection nếu chưa tồn tại
func createTimeSeriesCollection(db *mongo.Database, collectionName string, timeField, metaField, granularity string) error {
	if collectionExists(db, collectionName) {
		log.Printf("TimeSeries collection '%s' already exists, skipping creation", collectionName)
		return nil
	}

	tsOpts := options.TimeSeries().
		SetTimeField(timeField).
		SetMetaField(metaField).
		SetGranularity(granularity)
	collOpts := options.CreateCollection().SetTimeSeriesOptions(tsOpts)

	err := db.CreateCollection(context.TODO(), collectionName, collOpts)
	if err != nil {
		return err
	}

	log.Printf("TimeSeries collection '%s' created successfully!", collectionName)
	return nil
}

// createCollection tạo collection thường nếu chưa tồn tại
func createCollection(db *mongo.Database, collectionName string) error {
	if collectionExists(db, collectionName) {
		log.Printf("Collection '%s' already exists, skipping creation", collectionName)
		return nil
	}

	err := db.CreateCollection(context.TODO(), collectionName)
	if err != nil {
		return err
	}

	log.Printf("Collection '%s' created successfully!", collectionName)
	return nil
}

func InitCollection() {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)

	// Tạo time series collection cho messages
	err := createTimeSeriesCollection(db, "messages", "timestamp", "room_id", "seconds")
	if err != nil {
		log.Fatalf("Failed to create messages collection: %v", err)
	}

	// Tạo regular collection cho message unsend tracking
	// (Time-series collections do NOT support updating individual documents)
	err = createCollection(db, "message_unsends")
	if err != nil {
		log.Fatalf("Failed to create message_unsends collection: %v", err)
	}

	// Tạo collection cho chat_rooms
	err = createCollection(db, "chat_rooms")
	if err != nil {
		log.Fatalf("Failed to create chat_rooms collection: %v", err)
	}

	// Tạo collection cho posts
	err = createCollection(db, "posts")
	if err != nil {
		log.Fatalf("Failed to create posts collection: %v", err)
	}

	// Tạo collection cho comments
	err = createCollection(db, "comments")
	if err != nil {
		log.Fatalf("Failed to create comments collection: %v", err)
	}
	err = createCollection(db, "comment_trees")
	if err != nil {
		log.Fatalf("Failed to create comment_trees collection: %v", err)
	}

	// channel
	err = createCollection(db, "channels")
	if err != nil {
		log.Fatalf("Failed to create channels collection: %v", err)
	}

	// Tạo collection cho chat_room_users
	err = createCollection(db, "chat_room_users")
	if err != nil {
		log.Fatalf("Failed to create chat_room_users collection: %v", err)
	}

	// logs
	err = createCollection(db, "logs")
	if err != nil {
		log.Fatalf("Failed to create logs collection: %v", err)
	}

	// notifications
	err = createCollection(db, "notifications")
	if err != nil {
		log.Fatalf("Failed to create notifications collection: %v", err)
	}

	// user_notifications
	err = createCollection(db, "user_notifications")
	if err != nil {
		log.Fatalf("Failed to create user_notifications collection: %v", err)
	}

	// video_reports
	err = createCollection(db, "video_reports")
	if err != nil {
		log.Fatalf("Failed to create video_reports collection: %v", err)
	}

	// report_reasons
	err = createCollection(db, "report_reasons")
	if err != nil {
		log.Fatalf("Failed to create report_reasons collection: %v", err)
	}
	// roles
	err = createCollection(db, "roles")
	if err != nil {
		log.Fatalf("Failed to create roles collection: %v", err)
	}
	// permissions
	err = createCollection(db, "permissions")
	if err != nil {
		log.Fatalf("Failed to create permissions collection: %v", err)
	}
	// user_roles
	err = createCollection(db, "user_roles")
	if err != nil {
		log.Fatalf("Failed to create user_roles collection: %v", err)
	}
}
