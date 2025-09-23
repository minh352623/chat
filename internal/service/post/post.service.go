package post

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	IPostService interface {
		ListPostsWithCursor(ctx context.Context, cursor string, limit int, userID string) (*model.PostsCursorResponse, error)
		GetPostByID(ctx context.Context, postID string, userID string) (*model.PostResponse, error)
		CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest, key string) (*model.PostResponse, error)
		GetPostByIDWithComments(ctx context.Context, postID string, userID string, key string) (*model.PostWithComments, error)
		UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest, key string) (*model.PostResponse, error)
		DeletePost(ctx context.Context, postID string, userID string, key string) error
		ListPosts(ctx context.Context, req vo.ListPostReq, userID string) (*model.PostListResponse, error)
		ListPostsByAdmin(ctx context.Context, req vo.ListPostReq, userID string, key string) (*model.PostListResponse, error)
		LikePost(ctx context.Context, postID string, userID string, key string) error
		UnlikePost(ctx context.Context, postID string, userID string, key string) error
		GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	}

	IPostCacheService interface {
		GeneratePostCacheKey(postID string, operation string) string
		SerializePostData(data interface{}) (string, error)
		DeserializePostData(data string, result interface{}) error
		CachePost(ctx context.Context, postID string, data interface{}) error
		GetCachedPost(ctx context.Context, postID string, result interface{}) error
		InvalidatePostCache(ctx context.Context, postID string) error
	}
)

var (
	localPostService      IPostService
	localPostCacheService IPostCacheService
)

func InitPostService(postService IPostService) {
	localPostService = postService
}

func PostService() IPostService {
	if localPostService == nil {
		panic("IPostService not initialized")
	}
	return localPostService
}

func InitPostCacheService(postCacheService IPostCacheService) {
	localPostCacheService = postCacheService
}

func PostCacheService() IPostCacheService {
	if localPostCacheService == nil {
		panic("IPostCacheService not initialized")
	}
	return localPostCacheService
}
