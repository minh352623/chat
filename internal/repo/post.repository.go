package repo

import (
	"context"
	"ecom/internal/model"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	postCollection     = "posts"
	postLikeCollection = "post_likes"
)

type IPostRepository interface {
	CreatePost(ctx context.Context, post *model.Post) error
	GetPostByIDWithComments(ctx context.Context, id bson.ObjectID, userID string) (*model.PostWithComments, error)
	GetPostByID(ctx context.Context, postID bson.ObjectID, userID string) (*model.PostResponse, error)
	UpdatePost(ctx context.Context, id bson.ObjectID, update *model.UpdatePostRequest) error
	DeletePost(ctx context.Context, id bson.ObjectID) error
	ListPosts(ctx context.Context, page, pageSize int, participants []string, userID string) ([]*model.Post, int64, error)
	LikePost(ctx context.Context, postLike *model.PostLike) error
	UnlikePost(ctx context.Context, postID bson.ObjectID, userID string) error
	IsPostLiked(ctx context.Context, postID bson.ObjectID, userID string) (bool, error)
	GetPostLikes(ctx context.Context, postID primitive.ObjectID) (int64, error)
}

type postRepository struct {
	db          *mongo.Database
	commentRepo ICommentRepository
}

func NewPostRepo(db *mongo.Database, commentRepo ICommentRepository) IPostRepository {
	return &postRepository{
		db:          db,
		commentRepo: commentRepo,
	}
}

func (r *postRepository) CreatePost(ctx context.Context, post *model.Post) error {
	if post.ID.IsZero() {
		post.ID = bson.NewObjectID()
	}

	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	post.Likes = 0

	if post.Status == "" {
		post.Status = model.PostStatusPublished
	}

	if post.Media == nil {
		post.Media = []model.Media{}
	}
	if post.Tags == nil {
		post.Tags = []string{}
	}

	_, err := r.db.Collection(postCollection).InsertOne(ctx, post)
	return err
}

func (r *postRepository) GetPostByID(ctx context.Context, id bson.ObjectID, userId string) (*model.PostResponse, error) {
	var rawPost model.Post
	err := r.db.Collection(postCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&rawPost)
	if err != nil {
		return nil, err
	}
	return &model.PostResponse{
		ID:             rawPost.ID.Hex(),
		Title:          rawPost.Title,
		Type:           rawPost.Type,
		Description:    rawPost.Description,
		OwnerID:        rawPost.OwnerID,
		Content:        rawPost.Content,
		Media:          rawPost.Media,
		Likes:          rawPost.Likes,
		Tags:           rawPost.Tags,
		Status:         rawPost.Status,
		CreatedAt:      rawPost.CreatedAt,
		UpdatedAt:      rawPost.UpdatedAt,
		Participants:   rawPost.Participants,
		IsAllowComment: rawPost.IsAllowComment,
	}, nil
}

func (r *postRepository) GetPostByIDWithComments(ctx context.Context, id bson.ObjectID, userID string) (*model.PostWithComments, error) {
	var post model.PostWithComments
	rawPost, err := r.GetPostByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	postId, err := bson.ObjectIDFromHex(rawPost.ID)
	if err != nil {
		return nil, err
	}

	post.Post = model.Post{
		ID:             postId,
		Title:          rawPost.Title,
		Type:           rawPost.Type,
		Description:    rawPost.Description,
		OwnerID:        rawPost.OwnerID,
		Content:        rawPost.Content,
		Media:          rawPost.Media,
		Likes:          rawPost.Likes,
		Tags:           rawPost.Tags,
		Status:         rawPost.Status,
		Participants:   rawPost.Participants,
		IsAllowComment: rawPost.IsAllowComment,
		CreatedAt:      rawPost.CreatedAt,
		UpdatedAt:      rawPost.UpdatedAt,
	}

	commentsResponse, err := r.commentRepo.ListCommentsByPostIDWithCursor(ctx, id, "", 3, "6ffc602f-1f23-44cb-b604-5e2ca4de18be")
	if err != nil {
		post.Comments = []model.CommentReply{}
	} else {
		post.Comments = commentsResponse.Comments
	}

	return &post, nil
}

func (r *postRepository) UpdatePost(ctx context.Context, id bson.ObjectID, update *model.UpdatePostRequest) error {
	updateDoc := bson.M{"updated_at": time.Now()}

	if update.Content != "" {
		updateDoc["content"] = update.Content
	}

	if update.Status != "" {
		updateDoc["status"] = update.Status
	}

	if len(update.Media) > 0 {
		updateDoc["media"] = update.Media
	}

	_, err := r.db.Collection(postCollection).UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updateDoc},
	)
	return err
}

func (r *postRepository) DeletePost(ctx context.Context, id bson.ObjectID) error {
	_, err := r.db.Collection(postCollection).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	_, err = r.db.Collection(postLikeCollection).DeleteMany(ctx, bson.M{"post_id": id})
	if err != nil {
		return err
	}
	return err
}

func (r *postRepository) ListPosts(ctx context.Context, page, pageSize int, participants []string, userID string) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	skip := (page - 1) * pageSize

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize))

	filter := bson.M{"$or": []bson.M{
		bson.M{"owner_id": bson.M{"$eq": userID}},
		bson.M{"participants": bson.M{"$in": participants}},
	}}
	cursor, err := r.db.Collection(postCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var posts []*model.Post
	for cursor.Next(ctx) {
		var post model.Post
		if err := cursor.Decode(&post); err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(post)
		posts = append(posts, &post)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	count, err := r.db.Collection(postCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return posts, count, nil
}

func (r *postRepository) LikePost(ctx context.Context, postLike *model.PostLike) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	postLike.CreatedAt = time.Now()
	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"post_id": postLike.PostID,
			"user_id": postLike.UserID,
		},
	)
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	postLike.CreatedAt = time.Now()
	_, err = r.db.Collection(postLikeCollection).InsertOne(ctx, postLike)
	if err != nil {
		return err
	}

	_, err = r.db.Collection(postCollection).UpdateOne(
		ctx,
		bson.M{"_id": postLike.PostID},
		bson.M{"$inc": bson.M{"likes": 1}},
	)
	return err
}

func (r *postRepository) UnlikePost(ctx context.Context, postID bson.ObjectID, userID string) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	result, err := r.db.Collection(postLikeCollection).DeleteOne(
		ctx,
		bson.M{
			"post_id": postID,
			"user_id": userID,
		},
	)
	if err != nil {
		return err
	}

	if result.DeletedCount > 0 {
		_, err = r.db.Collection(postCollection).UpdateOne(
			ctx,
			bson.M{"_id": postID},
			bson.M{"$inc": bson.M{"likes": -1}},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *postRepository) IsPostLiked(ctx context.Context, postID bson.ObjectID, userID string) (bool, error) {
	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"post_id": postID,
			"user_id": userID,
		},
	)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *postRepository) GetPostLikes(ctx context.Context, postID primitive.ObjectID) (int64, error) {
	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{"post_id": postID},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}
