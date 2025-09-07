package comment

import (
	"context"
	"ecom/internal/model"
)

type (
	ICommentService interface {
		CreateComment(ctx context.Context, userID string, req *model.CreateCommentRequest) (*model.CommentReply, error)
		GetComment(ctx context.Context, commentID string, userID string) (*model.CommentReply, error)
		UpdateComment(ctx context.Context, commentID string, userID string, req *model.UpdateCommentRequest) (*model.CommentReply, error)
		DeleteComment(ctx context.Context, commentID string, userID string) error
		ListCommentsByPostID(ctx context.Context, postID string, page, pageSize int, userID string) (*model.CommentListResponse, error)
		LikeComment(ctx context.Context, commentID string, userID string) error
		UnlikeComment(ctx context.Context, commentID string, userID string) error
		PinComment(ctx context.Context, commentID string, userID string) error
		UnpinComment(ctx context.Context, commentID string, userID string) error
		GetPinnedCommentByPostID(ctx context.Context, postID string, userID string) (*model.CommentReply, error)
	}
)

var (
	localCommentService ICommentService
)

func InitCommentService(commentService ICommentService) {
	localCommentService = commentService
}

func CommentService() ICommentService {
	if localCommentService == nil {
		panic("CommentService not initialized")
	}
	return localCommentService
}
