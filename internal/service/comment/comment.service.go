package comment

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	ICommentService interface {
		CreateComment(ctx context.Context, userID string, req *model.CreateCommentRequest, key string) (*model.CommentReply, error)
		GetComment(ctx context.Context, commentID string, userID string, apiKey string) (*model.CommentReply, error)
		UpdateComment(ctx context.Context, commentID string, userID string, req *model.UpdateCommentRequest, apiKey string) (*model.CommentReply, error)
		DeleteComment(ctx context.Context, commentID string, userID string, apiKey string) (model.Comment, error)
		ListCommentsByIDsWithCursor(ctx context.Context, ids []string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
		ListRepliesByParentAndReplyToWithCursor(ctx context.Context, parentID string, replyToID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
		ListCommentsByPostID(ctx context.Context, postID string, page, pageSize int, userID string, key string) (*model.CommentListResponse, error)
		LikeComment(ctx context.Context, commentID string, userID string) (*model.Comment, error)
		UnlikeComment(ctx context.Context, commentID string, userID string) (*model.Comment, error)
		PinComment(ctx context.Context, commentID string, userID string, key string) (model.Comment, error)
		UnpinComment(ctx context.Context, commentID string, userID string, key string) (model.Comment, error)
		GetPinnedCommentByPostID(ctx context.Context, postID string, userID string, key string) (*model.CommentReply, error)
		CreateNewCommentTree(ctx context.Context, userID string, req *model.CreateCommentRequest, key string) (*model.CommentReply, error)

		// comment tree
		CreateCommentTree(ctx context.Context, req *vo.CreateCommentTreeRequest) error
		GetCommentTreeByPostID(ctx context.Context, postID string, parentCommentID string) ([]*model.CommentTree, error)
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
