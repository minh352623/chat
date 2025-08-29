package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var PostCollection = "posts"

type IPostRepository interface {
	CreatePost(ctx context.Context, post *model.Post) (*mongo.InsertOneResult, error)
	UpdateNumberLike(ctx context.Context, postID string, isIncrease bool) (*mongo.UpdateResult, error)
}
type PostRepository struct {
	db *mongo.Database
}

func NewPostRepository(db *mongo.Database) IPostRepository {
	return &PostRepository{db: db}
}
func (r *PostRepository) CreatePost(ctx context.Context, post *model.Post) (*mongo.InsertOneResult, error) {
	return r.db.Collection(PostCollection).InsertOne(ctx, post)
}

func (r *PostRepository) UpdateNumberLike(ctx context.Context, postID string, isIncrease bool) (*mongo.UpdateResult, error) {
	if isIncrease {
		return r.db.Collection(PostCollection).UpdateOne(ctx, bson.M{"_id": postID}, bson.M{"$inc": bson.M{"number_like": 1}})
	}
	return r.db.Collection(PostCollection).UpdateOne(ctx, bson.M{"_id": postID}, bson.M{"$inc": bson.M{"number_like": -1}})
}
