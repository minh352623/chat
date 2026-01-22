package repo

import (
	"context"

	"ecom/internal/service/user/dtos"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const userCollection = "users"

type IUserRepository interface {
	Create(ctx context.Context, user *dtos.UserBaseInfo) error
	FindByUsername(ctx context.Context, username string) (*dtos.UserBaseInfo, error)
	FindByEmail(ctx context.Context, email string) (*dtos.UserBaseInfo, error)
	FindByID(ctx context.Context, id string) (*dtos.UserBaseInfo, error)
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

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*dtos.UserBaseInfo, error) {
	var user dtos.UserBaseInfo
	err := r.db.Collection(userCollection).FindOne(ctx, bson.M{
		"username":   username,
		"is_deleted": false,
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
