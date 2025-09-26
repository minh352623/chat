package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

const (
	commentTreeCollection = "comment_trees"
)

// https://en.wikipedia.org/wiki/Nested_set_model
type ICommentTreeRepository interface {
	CreateCommentTree(ctx context.Context, commentTree *model.CreateCommentTreeRequest) error
	GetCommentTreeByPostID(ctx context.Context, postID bson.ObjectID, parentCommentID bson.ObjectID) ([]*model.CommentTree, error)
}

type commentTreeRepository struct {
	db *mongo.Database
}

func NewCommentTreeRepository(db *mongo.Database) ICommentTreeRepository {
	return &commentTreeRepository{db: db}
}

func (r *commentTreeRepository) CreateCommentTree(ctx context.Context, comment *model.CreateCommentTreeRequest) error {
	var rightValue int64
	if comment.ParentCommentID != nil && *comment.ParentCommentID != (bson.ObjectID{}) {
		global.Logger.Info("parentCommentID", zap.String("parentCommentID", comment.ParentCommentID.Hex()))
		var parentComment model.CommentTree
		err := r.db.Collection(commentTreeCollection).FindOne(ctx, bson.M{"_id": comment.ParentCommentID}).Decode(&parentComment)
		if err != nil {
			return err
		}
		rightValue = int64(parentComment.CommentRight)

		// update all comment_right >= rightValue with comment_right + 2 => increment 2
		_, err = r.db.Collection(commentTreeCollection).UpdateMany(ctx, bson.M{"comment_right": bson.M{"$gte": rightValue}}, bson.M{"$inc": bson.M{"comment_right": 2}})
		if err != nil {
			return err
		}
		// update all comment_left > rightValue with comment_left + 2
		_, err = r.db.Collection(commentTreeCollection).UpdateMany(ctx, bson.M{"comment_left": bson.M{"$gt": rightValue}}, bson.M{"$inc": bson.M{"comment_left": 2}})
		if err != nil {
			return err
		}
	} else {
		// get max right: sort by comment_right desc and limit 1
		var maxRight model.CommentTree
		err := r.db.Collection(commentTreeCollection).FindOne(ctx, bson.M{"post_id": comment.PostID}, options.FindOne().SetSort(bson.M{"comment_right": -1})).Decode(&maxRight)
		if err != nil {
			rightValue = 1
		} else {
			rightValue = int64(maxRight.CommentRight) + 1

		}
	}
	left := rightValue
	right := left + 1

	commentTree := model.CommentTree{
		ID:              bson.NewObjectID(),
		PostID:          comment.PostID,
		CommenterID:     comment.CommenterID,
		Content:         comment.Content,
		ParentCommentID: comment.ParentCommentID,
		CommentLeft:     int(left),
		CommentRight:    int(right),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	_, err := r.db.Collection(commentTreeCollection).InsertOne(ctx, commentTree)
	if err != nil {
		return err
	}

	return nil
}

func (r *commentTreeRepository) GetCommentTreeByPostID(ctx context.Context, postID bson.ObjectID, parentCommentID bson.ObjectID) ([]*model.CommentTree, error) {
	var commentTrees []*model.CommentTree
	global.Logger.Info("parentCommentID", zap.String("parentCommentID", parentCommentID.Hex()))
	if !parentCommentID.IsZero() || parentCommentID != (bson.ObjectID{}) {
		var parentComment model.CommentTree
		err := r.db.Collection(commentTreeCollection).FindOne(ctx, bson.M{"_id": parentCommentID}).Decode(&parentComment)
		if err != nil {
			return nil, err
		}
		// get all comment_left > parentComment.comment_left and comment_right <= parentComment.comment_right
		cursor, err := r.db.Collection(commentTreeCollection).Find(ctx, bson.M{"post_id": postID, "comment_left": bson.M{"$gt": parentComment.CommentLeft}, "comment_right": bson.M{"$lte": parentComment.CommentRight}}, options.Find().SetSort(bson.M{"comment_left": 1}))
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)
		if err = cursor.All(ctx, &commentTrees); err != nil {
			return nil, err
		}
		return commentTrees, nil
	}
	// parentCommentID is  zero
	global.Logger.Info("parentCommentID", zap.String("parentCommentID", parentCommentID.Hex()))
	// query parent comment is empty
	cursor, err := r.db.Collection(commentTreeCollection).Find(ctx, bson.M{"post_id": postID, "parent_comment_id": bson.M{"$exists": false}}, options.Find().SetSort(bson.M{"comment_left": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err = cursor.All(ctx, &commentTrees); err != nil {
		return nil, err
	}
	return commentTrees, nil
}
