package social

import "ecom/internal/service/social/impl"

var (
	localPostService    impl.IPostService
	localCommentService impl.CommentService
)

func InitPostService(postService impl.IPostService) {
	localPostService = postService
}

func GetPostService() impl.IPostService {
	if localPostService == nil {
		panic("IPostService not initialized")
	}
	return localPostService
}

func InitCommentService(commentService impl.CommentService) {
	localCommentService = commentService
}

func GetCommentService() impl.CommentService {
	if localCommentService == nil {
		panic("CommentService not initialized")
	}
	return localCommentService
}
