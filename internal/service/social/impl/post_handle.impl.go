package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type IPostService interface {
	GetPostByID(ctx context.Context, postID string, userID string) (*model.PostResponse, error)
	CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest) (*model.PostResponse, error)
	GetPostByIDWithComments(ctx context.Context, postID string, userID string) (*model.PostWithComments, error)
	UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest) (*model.PostResponse, error)
	DeletePost(ctx context.Context, postID string, userID string) error
	ListPosts(ctx context.Context, page, pageSize int, userID string) (*model.PostListResponse, error)
	LikePost(ctx context.Context, postID string, userID string) error
	UnlikePost(ctx context.Context, postID string, userID string) error
	GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string) (*model.CommentCursorResponse, error)
}

type postService struct {
	postRepo    repo.PostRepo
	commentRepo repo.CommentRepo
}

func NewPostService(postRepo repo.PostRepo, commentRepo repo.CommentRepo) IPostService {
	return &postService{
		postRepo:    postRepo,
		commentRepo: commentRepo,
	}
}
func (s *postService) GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string) (*model.CommentCursorResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return nil, errors.New("post not found")
	}

	return s.commentRepo.ListCommentsByPostIDWithCursor(ctx, id, cursor, limit, userID)
}

func (s *postService) GetPostByID(ctx context.Context, postID string, userID string) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err := s.postRepo.GetPostByID(ctx, id, userID)
	if err != nil {
		return nil, errors.New("post not found")
	}

	return post, nil
}

func (s *postService) GetPostByIDWithComments(ctx context.Context, postId string, userID string) (*model.PostWithComments, error) {
	var post *model.PostWithComments
	id, err := bson.ObjectIDFromHex(postId)

	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	commentsResponse, err := s.commentRepo.ListCommentsByPostIDWithCursor(ctx, id, "", 3, userID)
	if err != nil {
		post.Comments = []model.CommentReply{}
	} else {
		post.Comments = commentsResponse.Comments
	}

	return post, nil
}

func (s *postService) CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest) (*model.PostResponse, error) {
	post := &model.Post{
		OwnerID: userID,
		Content: req.Content,
		Media:   req.Media,
		Status:  model.PostStatusPublished,
	}

	if err := s.postRepo.CreatePost(ctx, post); err != nil {
		return nil, err
	}

	return &model.PostResponse{
		ID:        post.ID.Hex(),
		OwnerID:   post.OwnerID,
		Content:   post.Content,
		Media:     post.Media,
		Likes:     post.Likes,
		Status:    post.Status,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
		Liked:     false,
	}, nil
}

func (s *postService) GetPost(ctx context.Context, postID string, userID string) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err := s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return nil, errors.New("post not found")
	}

	liked := false
	if userID != "" {
		liked, _ = s.postRepo.IsPostLiked(ctx, id, userID)
	}

	return &model.PostResponse{
		ID:        post.ID.Hex(),
		OwnerID:   post.OwnerID,
		Content:   post.Content,
		Media:     post.Media,
		Likes:     post.Likes,
		Status:    post.Status,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
		Liked:     liked,
	}, nil
}

func (s *postService) UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err := s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return nil, errors.New("post not found")
	}

	if post.OwnerID != userID {
		return nil, errors.New("unauthorized to perform this action")
	}

	if err := s.postRepo.UpdatePost(ctx, id, req); err != nil {
		return nil, err
	}

	updatedPost, err := s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	liked, _ := s.postRepo.IsPostLiked(ctx, id, userID)

	return &model.PostResponse{
		ID:        updatedPost.ID.Hex(),
		OwnerID:   updatedPost.OwnerID,
		Content:   updatedPost.Content,
		Media:     updatedPost.Media,
		Likes:     updatedPost.Likes,
		Status:    updatedPost.Status,
		CreatedAt: updatedPost.CreatedAt,
		UpdatedAt: updatedPost.UpdatedAt,
		Liked:     liked,
	}, nil
}

func (s *postService) DeletePost(ctx context.Context, postID string, userID string) error {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	post, err := s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return errors.New("post not found")
	}

	if post.OwnerID != userID {
		return errors.New("unauthorized to perform this action")
	}

	return s.postRepo.DeletePost(ctx, id)
}

func (s *postService) ListPosts(ctx context.Context, page, pageSize int, userID string) (*model.PostListResponse, error) {
	posts, totalCount, err := s.postRepo.ListPosts(ctx, page, pageSize, []string{userID}, userID)
	if err != nil {
		return nil, err
	}

	postResponses := make([]model.PostResponse, 0, len(posts))
	for _, post := range posts {
		liked := false
		if userID != "" {
			liked, _ = s.postRepo.IsPostLiked(ctx, post.ID, userID)
		}

		postResponses = append(postResponses, model.PostResponse{
			ID:        post.ID.Hex(),
			OwnerID:   post.OwnerID,
			Content:   post.Content,
			Media:     post.Media,
			Likes:     post.Likes,
			Status:    post.Status,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
			Liked:     liked,
		})
	}

	return &model.PostListResponse{
		Posts:      postResponses,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (s *postService) LikePost(ctx context.Context, postID string, userID string) error {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return errors.New("post not found")
	}

	postLike := &model.PostLike{
		PostID: id,
		UserID: userID,
	}

	return s.postRepo.LikePost(ctx, postLike)
}

func (s *postService) UnlikePost(ctx context.Context, postID string, userID string) error {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID)
	if err != nil {
		return errors.New("post not found")
	}

	return s.postRepo.UnlikePost(ctx, id, userID)
}
