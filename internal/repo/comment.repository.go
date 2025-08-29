package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var CommentCollection = "comments"

type ICommentRepository interface {
	CreateComment(ctx context.Context, comment *model.Comment) (*mongo.InsertOneResult, error)
	CreateCommentReply(ctx context.Context, commentReply *model.CommentReply) (*mongo.InsertOneResult, error)
	CountCommentByPostID(ctx context.Context, postID string) (int64, error)
}

type CommentRepository struct {
	db *mongo.Database
}

func NewCommentRepository(db *mongo.Database) ICommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) CreateComment(ctx context.Context, comment *model.Comment) (*mongo.InsertOneResult, error) {
	return r.db.Collection(CommentCollection).InsertOne(ctx, comment)
}

func (r *CommentRepository) CreateCommentReply(ctx context.Context, commentReply *model.CommentReply) (*mongo.InsertOneResult, error) {
	return r.db.Collection(CommentCollection).InsertOne(ctx, commentReply)
}

func (r *CommentRepository) CountCommentByPostID(ctx context.Context, postID string) (int64, error) {
	return r.db.Collection(CommentCollection).CountDocuments(ctx, bson.M{"post_id": postID})
}
