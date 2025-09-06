package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/post"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type postServiceImpl struct {
	postRepo    repo.IPostRepository
	commentRepo repo.ICommentRepository
}

func NewPostServiceImpl(
	postRepo repo.IPostRepository,
	commentRepo repo.ICommentRepository,
) post.IPostService {
	return &postServiceImpl{
		postRepo:    postRepo,
		commentRepo: commentRepo,
	}
}

func (s *postServiceImpl) GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string) (*model.CommentCursorResponse, error) {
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

func (s *postServiceImpl) GetPostByID(ctx context.Context, postID string, userID string) (*model.PostResponse, error) {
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

func (s *postServiceImpl) GetPostByIDWithComments(ctx context.Context, postId string, userID string) (*model.PostWithComments, error) {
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

func (s *postServiceImpl) CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest) (*model.PostResponse, error) {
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

func (s *postServiceImpl) GetPost(ctx context.Context, postID string, userID string) (*model.PostResponse, error) {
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

func (s *postServiceImpl) UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest) (*model.PostResponse, error) {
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

func (s *postServiceImpl) DeletePost(ctx context.Context, postID string, userID string) error {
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

func (s *postServiceImpl) ListPosts(ctx context.Context, page, pageSize int, userID string) (*model.PostListResponse, error) {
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

func (s *postServiceImpl) LikePost(ctx context.Context, postID string, userID string) error {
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

func (s *postServiceImpl) UnlikePost(ctx context.Context, postID string, userID string) error {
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
