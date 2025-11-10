package post

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/notification/types"
	"ecom/internal/vo"
)

type (
	IPostService interface {
		ListPostsWithCursor(ctx context.Context, cursor string, limit int, userID string, apiKey string) (*model.PostsCursorResponse, error)
		UserReactToPost(ctx context.Context, cursor string, limit int, postID string, apiKey string, userID string) (*model.UserReactToPostCursorResponse, error)
		GetPostByID(ctx context.Context, postID string, userID string, apiKey string) (*model.PostResponse, error)
		CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest, key string) (*model.PostResponse, error)
		GetPostByIDWithComments(ctx context.Context, postID string, userID string, key string) (*model.PostWithComments, error)
		UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest, key string) (*model.PostResponse, error)
		DeletePost(ctx context.Context, postID string, userID string, key string) error
		ListPosts(ctx context.Context, req vo.ListPostReq, userID string, apiKey string, roleSlug string) (*model.PostListResponse, error)
		ListPostsByAdmin(ctx context.Context, req vo.ListPostReq, userID string, key string) (*model.PostListResponse, error)
		LikePost(ctx context.Context, postID string, userID string, key string) error
		UnlikePost(ctx context.Context, postID string, userID string, key string) error
		GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
		GetPostCommentsByTreeNodes(ctx context.Context, postID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	}

	IPostCacheService interface {
		GeneratePostCacheKey(postID string, operation string) string
		SerializePostData(data interface{}) (string, error)
		DeserializePostData(data string, result interface{}) error
		CachePost(ctx context.Context, postID string, data interface{}) error
		GetCachedPost(ctx context.Context, postID string, result interface{}) error
		InvalidatePostCache(ctx context.Context, postID string) error
		CacheIsLikedPost(ctx context.Context, postID string, userId string, isLiked bool) error
		GetCachedIsLikedPost(ctx context.Context, postID string, userId string, result *bool) error
		CacheTotalComments(ctx context.Context, postID string, total int64) error
		GetCachedTotalComments(ctx context.Context, postID string, total *int64) error
		CacheTotalUnreadComments(ctx context.Context, postID string, data map[string]interface{}, roleID string) error
		GetCachedTotalUnreadComments(ctx context.Context, postID string, data *map[string]interface{}, roleID string) error
	}
)

type IPostNotificationService interface {
	SendPostNotifications(ctx context.Context, post *model.Post, key string, notificationID string) error
	GetPostParticipants(ctx context.Context, post *model.Post, key string) ([]string, error)
	BuildPostNotificationPayload(post *model.Post, recipientID string) types.NotificationData
}

var (
	localPostService             IPostService
	localPostCacheService        IPostCacheService
	localPostNotificationService IPostNotificationService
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

func InitPostNotificationService(postNotificationService IPostNotificationService) {
	localPostNotificationService = postNotificationService
}

func PostNotificationService() IPostNotificationService {
	return localPostNotificationService
}

func PostCacheService() IPostCacheService {
	if localPostCacheService == nil {
		panic("IPostCacheService not initialized")
	}
	return localPostCacheService
}
