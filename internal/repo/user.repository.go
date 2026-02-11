package repo

import (
	"context"
	"time"

	"ecom/internal/service/user/dtos"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const userCollection = "users"

type IUserRepository interface {
	Create(ctx context.Context, user *dtos.UserBaseInfo) error
	FindByUsernameAndEmail(ctx context.Context, username string) (*dtos.UserBaseInfo, error)
	FindByEmail(ctx context.Context, email string) (*dtos.UserBaseInfo, error)
	FindByID(ctx context.Context, id string) (*dtos.UserBaseInfo, error)
	Update(ctx context.Context, id string, update *dtos.UpdateProfileDTO) error
	FindAllWithPagination(ctx context.Context, page, limit int64) ([]dtos.UserBaseInfo, int64, error)
	ListUserByIDs(ctx context.Context, ids []string) ([]dtos.UserBaseInfo, int64, error)
}

type userRepository struct {
	db *mongo.Database
}

func NewUserRepository(db *mongo.Database) IUserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *dtos.UserBaseInfo) error {
	_, err := r.db.Collection(userCollection).InsertOne(ctx, user)
	return err
}

func (r *userRepository) FindByUsernameAndEmail(ctx context.Context, username string) (*dtos.UserBaseInfo, error) {
	var user dtos.UserBaseInfo
	err := r.db.Collection(userCollection).FindOne(ctx, bson.M{
		"$or": []bson.M{
			{"username": username, "is_deleted": false},
			{"email": username, "is_deleted": false},
		},
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*dtos.UserBaseInfo, error) {
	var user dtos.UserBaseInfo
	err := r.db.Collection(userCollection).FindOne(ctx, bson.M{
		"email": email,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*dtos.UserBaseInfo, error) {
	var user dtos.UserBaseInfo
	err := r.db.Collection(userCollection).FindOne(ctx, bson.M{
		"_id":        id,
		"is_deleted": false,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, id string, update *dtos.UpdateProfileDTO) error {
	updateDoc := bson.M{}

	if update.FirstName != nil {
		updateDoc["first_name"] = *update.FirstName
	}

	if update.LastName != nil {
		updateDoc["last_name"] = *update.LastName
	}

	if update.Avatar != nil {
		updateDoc["avatar"] = *update.Avatar
	}

	if update.Gender != nil {
		updateDoc["gender"] = *update.Gender
	}

	if len(updateDoc) == 0 {
		return nil
	}

	updateDoc["updated_at"] = time.Now()

	_, err := r.db.Collection(userCollection).UpdateOne(ctx, bson.M{
		"_id":        id,
		"is_deleted": false,
	}, bson.M{
		"$set": updateDoc,
	})

	return err
}

func (r *userRepository) FindAllWithPagination(ctx context.Context, page, limit int64) ([]dtos.UserBaseInfo, int64, error) {
	skip := (page - 1) * limit
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"created_at": -1})

	filter := bson.M{"is_deleted": false}

	total, err := r.db.Collection(userCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := r.db.Collection(userCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []dtos.UserBaseInfo
	if err = cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) ListUserByIDs(ctx context.Context, ids []string) ([]dtos.UserBaseInfo, int64, error) {
	filter := bson.M{"is_deleted": false, "_id": bson.M{"$in": ids}}

	total, err := r.db.Collection(userCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := r.db.Collection(userCollection).Find(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []dtos.UserBaseInfo
	if err = cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
