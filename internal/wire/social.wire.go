package wire

import (
	"ecom/internal/controller/comment"
	"ecom/internal/controller/post"
	"ecom/internal/repo"
	"ecom/internal/service/social"

	"github.com/google/wire"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// SocialSet provides the wire set for social features
var SocialSet = wire.NewSet(
	ProvidePostRepo,
	ProvideCommentRepo,
	ProvidePostService,
	ProvideCommentService,
	ProvidePostController,
	ProvideCommentController,
)

// ProvidePostRepo provides a post repository
func ProvidePostRepo(db *mongo.Database, commentRepo repo.CommentRepo) repo.PostRepo {
	return repo.NewPostRepo(db, commentRepo)
}

// ProvideCommentRepo provides a comment repository
func ProvideCommentRepo(db *mongo.Database) repo.CommentRepo {
	return repo.NewCommentRepo(db)
}

// ProvidePostService provides a post service
func ProvidePostService(postRepo repo.PostRepo, commentRepo repo.CommentRepo) social.PostService {
	return social.NewPostService(postRepo, commentRepo)
}

// ProvideCommentService provides a comment service
func ProvideCommentService(commentRepo repo.CommentRepo, postRepo repo.PostRepo) social.CommentService {
	return social.NewCommentService(commentRepo, postRepo)
}

// ProvidePostController provides a post controller
func ProvidePostController(postService social.PostService) *post.PostController {
	return post.NewPostController(postService)
}

// ProvideCommentController provides a comment controller
func ProvideCommentController(commentService social.CommentService) *comment.CommentController {
	return comment.NewCommentController(commentService)
}
