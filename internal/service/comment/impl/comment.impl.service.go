package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/comment"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type commentService struct {
	commentRepo     repo.ICommentRepository
	postRepo        repo.IPostRepository
	commentTreeRepo repo.ICommentTreeRepository
}

func NewCommentService(
	commentRepo repo.ICommentRepository,
	postRepo repo.IPostRepository,
	commentTreeRepo repo.ICommentTreeRepository,
) comment.ICommentService {
	return &commentService{
		commentRepo:     commentRepo,
		postRepo:        postRepo,
		commentTreeRepo: commentTreeRepo,
	}
}

func (s *commentService) CreateNewCommentTree(ctx context.Context, userID string, req *model.CreateCommentRequest, key string) (*model.CommentReply, error) {
	postID, err := bson.ObjectIDFromHex(req.PostID)
	commentId := bson.NewObjectID()
	if err != nil {
		return nil, errors.New("invalid postItem ID")
	}

	userInfo, err := user.UserService().GetUserByID(ctx, userID, key)
	if err != nil {
		return nil, err
	}
	postItem, err := s.postRepo.GetPostByID(ctx, postID, userID, key)

	if err != nil {
		return nil, errors.New("postItem not found")
	}

	if !postItem.IsAllowComment {
		return nil, errors.New("postItem not allow comment")
	}

	commentArgs := model.CommentTree{
		ID:          commentId,
		PostID:      postID,
		CommenterID: userID,
		Content:     req.Content,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	commentReply := model.CommentReply{
		ID:          commentId,
		PostID:      postID,
		CommenterID: userID,
		Content:     req.Content,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	var (
		repliedCommenter model.AuthorBaseInfoDto
	)

	replyToComment := &model.ReplyToComment{}

	if req.ParentCommentID != "" {
		parentCommentID, err := bson.ObjectIDFromHex(req.ParentCommentID)
		if err != nil {
			return nil, errors.New("invalid parent comment ID")
		}
		parentComment, err := s.commentRepo.GetCommentByID(ctx, parentCommentID)
		if err != nil {
			return nil, errors.New("parent comment not found")
		}
		if parentComment.PostID != postID {
			return nil, errors.New("parent comment not found")
		}

		if req.ReplyToCommentID != "" {
			if replyToComment.ReplyToCommentID != nil && *replyToComment.ParentCommentID != parentComment.ID {
				return nil, errors.New("parent comment is not reply to comment")
			}
			commentReply.ReplyToCommentID = &replyToComment.ID
		} else {
			replyToCommentId, err := bson.ObjectIDFromHex(req.ParentCommentID)
			if err != nil {
				return nil, errors.New("invalid reply to comment ID")
			}

			reply, err := s.commentRepo.GetCommentByID(ctx, replyToCommentId)
			user, err := user.UserService().GetUserByID(ctx, reply.CommenterID, key)
			if err != nil {
				return nil, err
			}
			repliedCommenter.ID = user.ID
			repliedCommenter.Email = user.Email
			repliedCommenter.FirstName = user.FirstName
			repliedCommenter.LastName = user.LastName
			repliedCommenter.Avatar = user.Avatar

			replyToComment = &model.ReplyToComment{
				ID:               reply.ID,
				PostID:           reply.PostID,
				CommenterID:      reply.CommenterID,
				Content:          reply.Content,
				Likes:            reply.Likes,
				Commenter:        repliedCommenter,
				ParentCommentID:  reply.ParentCommentID,
				ReplyToCommentID: reply.ReplyToCommentID,
				TimePin:          reply.TimePin,
				CreatedAt:        reply.CreatedAt,
				UpdatedAt:        reply.UpdatedAt,
			}

			commentReply.ReplyToCommentID = &replyToComment.ID
			commentReply.ReplyToComment = replyToComment
		}

		commentArgs.ParentCommentID = &parentCommentID
		commentReply.ParentCommentID = &parentCommentID
	}

	if err := s.commentRepo.CreateNewCommentTree(ctx, &commentArgs); err != nil {
		return nil, err
	}

	var timePin *time.Time

	commentRely := model.CommentReply{
		ID:          commentReply.ID,
		PostID:      postID,
		CommenterID: commentReply.CommenterID,
		Commenter: model.AuthorBaseInfoDto{
			ID:        userInfo.ID,
			Email:     userInfo.Email,
			FirstName: userInfo.FirstName,
			LastName:  userInfo.LastName,
			Avatar:    userInfo.Avatar,
		},
		Content:   commentReply.Content,
		Likes:     commentReply.Likes,
		TimePin:   timePin,
		CreatedAt: commentReply.CreatedAt,
		UpdatedAt: commentReply.UpdatedAt,
		Liked:     false,
	}

	if commentReply.TimePin != nil && !commentReply.TimePin.IsZero() {
		commentRely.TimePin = commentReply.TimePin
	}

	if req.ParentCommentID != "" {
		commentRely.ReplyToCommentID = &replyToComment.ID
		commentRely.ReplyToComment = replyToComment
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("Comment notification panic", zap.Any("error", r))
			}
		}()
		postItem, err := s.postRepo.GetPostRawByID(ctx, commentRely.PostID)
		if err != nil {
			global.Logger.Error("Failed to get postItem for notification", zap.Error(err))
			return
		}
		if err := comment.CommentNotificationService().SendCommentNotifications(ctx, &commentRely, postItem, key); err != nil {
			global.Logger.Error("Failed to send comment notifications", zap.Error(err))
		}
	}()

	cachedTotal, err := s.postRepo.GetPostTotalComments(ctx, postID)
	_ = post.PostCacheService().CacheTotalComments(ctx, req.PostID, cachedTotal+1)
	postItem, err = s.postRepo.GetPostByID(ctx, postID, userID, key)

	if err == nil {
		_ = post.PostCacheService().CachePost(ctx, postItem.ID, postItem)
	}

	if err != nil {
		return nil, err
	}

	return &commentRely, nil
}

func (s *commentService) ListCommentsByIDsWithCursor(ctx context.Context, ids []string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	var parsedIds []bson.ObjectID

	for _, id := range ids {
		fmt.Print("id", id)
		parsedID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return nil, errors.New("invalid comment ID")
		}
		parsedIds = append(parsedIds, parsedID)
	}
	return s.commentRepo.ListCommentsByIDsWithCursor(ctx, parsedIds, cursor, limit, userID, key)
}

func (s *commentService) ListRepliesByParentAndReplyToWithCursor(ctx context.Context, parentID string, replyToID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	parsedParentID, err := bson.ObjectIDFromHex(parentID)
	if err != nil {
		return nil, errors.New("invalid parent ID")
	}
	parsedReplyToID, err := bson.ObjectIDFromHex(replyToID)
	if err != nil {
		return nil, errors.New("invalid reply to ID")
	}

	return s.commentRepo.ListRepliesByParentAndReplyToWithCursor(ctx, parsedParentID, parsedReplyToID, cursor, limit, userID, key)
}

func (s *commentService) PinComment(ctx context.Context, commentID string, userID string, key string) (model.Comment, error) {
	var (
		userInfo    *vo.UserDto
		commentInfo *model.Comment
		err         error
		wg          sync.WaitGroup
	)

	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return model.Comment{}, errors.New("invalid comment ID")
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		commentInfo, err = s.commentRepo.GetCommentByID(ctx, id)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, key)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if commentInfo == nil {
		return model.Comment{}, errors.New("comment not found")
	}

	postInfo, err := s.postRepo.GetPostRawByID(ctx, commentInfo.PostID)

	if postInfo == nil {
		return model.Comment{}, errors.New("post is not available")
	}

	ownerInfo, err := user.UserService().GetUserByID(ctx, postInfo.OwnerID, key)

	isPin := false
	if err == nil {
		if ownerInfo.Role.Slug == userInfo.Role.Slug {
			isPin = true
		}
	} else {
		if postInfo.OwnerID == userID {
			isPin = true
		}
	}

	if !isPin {
		return model.Comment{}, errors.New("unauthorized to perform this action")
	}

	timePin, err := s.commentRepo.PinComment(ctx, id, userID)
	if err != nil {
		return model.Comment{}, err
	}
	commentInfo.TimePin = timePin

	return *commentInfo, nil
}

func (s *commentService) UnpinComment(ctx context.Context, commentID string, userID string, key string) (model.Comment, error) {
	var (
		userInfo    *vo.UserDto
		commentInfo *model.Comment
		err         error
		wg          sync.WaitGroup
	)

	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return model.Comment{}, errors.New("invalid comment ID")
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		commentInfo, err = s.commentRepo.GetCommentByID(ctx, id)
		if commentInfo == nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, key)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if commentInfo == nil {
		return model.Comment{}, errors.New("comment not found")
	}

	postInfo, err := s.postRepo.GetPostRawByID(ctx, commentInfo.PostID)

	if postInfo == nil {
		return model.Comment{}, errors.New("post is not available")
	}

	ownerInfo, _ := user.UserService().GetUserByID(ctx, postInfo.OwnerID, key)

	isUnpin := false
	if userInfo != nil {
		if ownerInfo != nil && ownerInfo.Role.Slug == userInfo.Role.Slug {
			isUnpin = true
		}
	} else {
		if postInfo.OwnerID == userID {
			isUnpin = true
		}
	}

	if !isUnpin {
		return model.Comment{}, errors.New("unauthorized to perform this action")
	}

	err = s.commentRepo.UnpinComment(ctx, id, userID)
	if err != nil {
		return model.Comment{}, err
	}
	var timePin *time.Time
	commentInfo.TimePin = timePin

	return *commentInfo, nil
}

func (s *commentService) CreateComment(ctx context.Context, userID string, req *model.CreateCommentRequest, key string) (*model.CommentReply, error) {
	postID, err := bson.ObjectIDFromHex(req.PostID)
	commentId := bson.NewObjectID()
	var (
		parentCommentID bson.ObjectID
	)
	if err != nil {
		return nil, errors.New("invalid postItem ID")
	}

	userInfo, err := user.UserService().GetUserByID(ctx, userID, key)
	if err != nil {
		return nil, err
	}
	postItem, err := s.postRepo.GetPostByID(ctx, postID, userID, key)

	if err != nil {
		return nil, errors.New("postItem not found")
	}

	if !postItem.IsAllowComment {
		return nil, errors.New("postItem not allow comment")
	}

	commentArgs := model.Comment{
		ID:          commentId,
		PostID:      postID,
		CommenterID: userID,
		Content:     req.Content,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	commentReply := model.CommentReply{
		ID:          commentId,
		PostID:      postID,
		CommenterID: userID,
		Content:     req.Content,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	var repliedCommenter model.AuthorBaseInfoDto

	replyToComment := &model.ReplyToComment{}

	if req.ReplyToCommentID != "" {
		if req.ParentCommentID == "" {
			return nil, errors.New("parent comment ID is required")
		}
		replyToCommentId, err := bson.ObjectIDFromHex(req.ReplyToCommentID)
		if err != nil {
			return nil, errors.New("invalid reply t comment ID")
		}

		reply, err := s.commentRepo.GetCommentByID(ctx, replyToCommentId)

		if err != nil {
			return nil, errors.New("reply to comment not found")
		}
		if reply.PostID != postID {
			return nil, errors.New("reply to comment not found")
		}

		user, err := user.UserService().GetUserByID(ctx, reply.CommenterID, key)
		if err != nil {
			return nil, err
		}
		repliedCommenter.ID = user.ID
		repliedCommenter.Email = user.Email
		repliedCommenter.FirstName = user.FirstName
		repliedCommenter.LastName = user.LastName
		repliedCommenter.Avatar = user.Avatar

		replyToComment = &model.ReplyToComment{
			ID:               reply.ID,
			PostID:           reply.PostID,
			CommenterID:      reply.CommenterID,
			Content:          reply.Content,
			Likes:            reply.Likes,
			Commenter:        repliedCommenter,
			ParentCommentID:  reply.ParentCommentID,
			ReplyToCommentID: reply.ReplyToCommentID,
			TimePin:          reply.TimePin,
			CreatedAt:        reply.CreatedAt,
			UpdatedAt:        reply.UpdatedAt,
		}
	}
	if req.ParentCommentID != "" {
		parentCommentID, err = bson.ObjectIDFromHex(req.ParentCommentID)
		if err != nil {
			return nil, errors.New("invalid parent comment ID")
		}
		parentComment, err := s.commentRepo.GetCommentByID(ctx, parentCommentID)
		if err != nil {
			return nil, errors.New("parent comment not found")
		}
		if parentComment.PostID != postID {
			return nil, errors.New("parent comment not found")
		}

		if req.ReplyToCommentID != "" {
			if replyToComment.ReplyToCommentID != nil && *replyToComment.ParentCommentID != parentComment.ID {
				return nil, errors.New("parent comment is not reply to comment")
			}
			commentReply.ReplyToCommentID = &replyToComment.ID
			commentArgs.ReplyToCommentID = &replyToComment.ID
		} else {
			replyToCommentId, err := bson.ObjectIDFromHex(req.ParentCommentID)
			if err != nil {
				return nil, errors.New("invalid reply t comment ID")
			}

			reply, err := s.commentRepo.GetCommentByID(ctx, replyToCommentId)
			user, err := user.UserService().GetUserByID(ctx, reply.CommenterID, key)
			if err != nil {
				return nil, err
			}
			repliedCommenter.ID = user.ID
			repliedCommenter.Email = user.Email
			repliedCommenter.FirstName = user.FirstName
			repliedCommenter.LastName = user.LastName
			repliedCommenter.Avatar = user.Avatar

			replyToComment = &model.ReplyToComment{
				ID:               reply.ID,
				PostID:           reply.PostID,
				CommenterID:      reply.CommenterID,
				Content:          reply.Content,
				Likes:            reply.Likes,
				Commenter:        repliedCommenter,
				ParentCommentID:  reply.ParentCommentID,
				ReplyToCommentID: reply.ReplyToCommentID,
				TimePin:          reply.TimePin,
				CreatedAt:        reply.CreatedAt,
				UpdatedAt:        reply.UpdatedAt,
			}

			commentArgs.ReplyToCommentID = &replyToComment.ID
			commentReply.ReplyToCommentID = &replyToComment.ID
			commentReply.ReplyToComment = replyToComment
		}

		commentArgs.ParentCommentID = &parentCommentID
		commentReply.ParentCommentID = &parentCommentID
	}

	if err := s.commentRepo.CreateComment(ctx, &commentArgs); err != nil {
		return nil, err
	}

	var timePin *time.Time

	commentRely := model.CommentReply{
		ID:          commentReply.ID,
		PostID:      postID,
		CommenterID: commentReply.CommenterID,
		Commenter: model.AuthorBaseInfoDto{
			ID:        userInfo.ID,
			Email:     userInfo.Email,
			FirstName: userInfo.FirstName,
			LastName:  userInfo.LastName,
			Avatar:    userInfo.Avatar,
		},
		Content:   commentReply.Content,
		Likes:     commentReply.Likes,
		TimePin:   timePin,
		CreatedAt: commentReply.CreatedAt,
		UpdatedAt: commentReply.UpdatedAt,
		Liked:     false,
	}

	if commentReply.TimePin != nil && !commentReply.TimePin.IsZero() {
		commentRely.TimePin = commentReply.TimePin
	}

	if req.ParentCommentID != "" {
		commentRely.ReplyToCommentID = &replyToComment.ID
		commentRely.ReplyToComment = replyToComment
		commentRely.ParentCommentID = &parentCommentID
	}

	rawPost, err := s.postRepo.GetPostRawByID(ctx, commentRely.PostID)
	if err == nil {
		if err := comment.CommentNotificationService().SendCommentNotifications(ctx, &commentRely, rawPost, key); err != nil {
			global.Logger.Error("Failed to send comment notifications", zap.Error(err))
		}
	}

	cachedTotal, err := s.postRepo.GetPostTotalComments(ctx, postID)
	_ = post.PostCacheService().CacheTotalComments(ctx, req.PostID, cachedTotal+1)
	postItem, err = s.postRepo.GetPostByID(ctx, postID, userID, key)

	if err == nil {
		_ = post.PostCacheService().CachePost(ctx, postItem.ID, postItem)
	}

	if err != nil {
		return nil, err
	}

	return &commentRely, nil
}

func (s *commentService) GetComment(ctx context.Context, commentID string, userID string, apiKey string) (*model.CommentReply, error) {
	id, err := bson.ObjectIDFromHex(commentID)
	var (
		wg               sync.WaitGroup
		userNotification *model.UserNotification
		commenterInfo    *vo.UserDto
		isRead           bool
	)
	if err != nil {
		fmt.Println(commentID)
		return nil, errors.New("invalid commentItem ID")
	}

	commentItem, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return nil, errors.New("commentItem not found")
	}

	// Get commenter info
	wg.Add(2)
	go func() {
		defer wg.Done()
		commenterInfo, err = user.UserService().GetUserByID(ctx, commentItem.CommenterID, apiKey)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		userNotification, err = s.commentRepo.GetCommentNotificationByID(ctx, commentItem.ID)
	}()
	wg.Wait()
	if err != nil {
		return nil, err
	}

	commenter := model.AuthorBaseInfoDto{
		ID:        commenterInfo.ID,
		Email:     commenterInfo.Email,
		FirstName: commenterInfo.FirstName,
		LastName:  commenterInfo.LastName,
		Avatar:    commenterInfo.Avatar,
	}

	liked := false
	if userID != "" {
		liked, _ = s.commentRepo.IsCommentLiked(ctx, id, userID)
	}

	var timePin *time.Time
	if commentItem.TimePin != nil && !commentItem.TimePin.IsZero() {
		timePin = commentItem.TimePin
	}

	// Get reply to comment if exists
	var replyToComment *model.ReplyToComment
	if commentItem.ReplyToCommentID != nil && !commentItem.ReplyToCommentID.IsZero() {
		replyToCommentItem, err := s.commentRepo.GetCommentByID(ctx, *commentItem.ReplyToCommentID)
		if err == nil && replyToCommentItem != nil {
			replyToUser, err := user.UserService().GetUserByID(ctx, replyToCommentItem.CommenterID, apiKey)
			if err == nil {
				replyToComment = &model.ReplyToComment{
					ID:               replyToCommentItem.ID,
					PostID:           replyToCommentItem.PostID,
					CommenterID:      replyToCommentItem.CommenterID,
					Content:          replyToCommentItem.Content,
					Likes:            replyToCommentItem.Likes,
					ParentCommentID:  replyToCommentItem.ParentCommentID,
					ReplyToCommentID: replyToCommentItem.ReplyToCommentID,
					TimePin:          replyToCommentItem.TimePin,
					CreatedAt:        replyToCommentItem.CreatedAt,
					UpdatedAt:        replyToCommentItem.UpdatedAt,
					Commenter: model.AuthorBaseInfoDto{
						ID:        replyToUser.ID,
						Email:     replyToUser.Email,
						FirstName: replyToUser.FirstName,
						LastName:  replyToUser.LastName,
						Avatar:    replyToUser.Avatar,
					},
				}
			}
		}
	}

	// Get count of direct replies
	var repliesCount int64 = 0
	if commentItem.ParentCommentID == nil || commentItem.ParentCommentID.IsZero() {
		// This is a top-level comment, count its direct replies
		_, count, err := s.commentRepo.ListRepliesByCommentID(ctx, id, 1, 1)
		if err == nil {
			repliesCount = count
		}
	}

	// Get direct replies (only those with reply_to_comment_id = null)
	var repliedComments []model.RepliedComment
	if commentItem.ParentCommentID == nil || commentItem.ParentCommentID.IsZero() {
		// This is a top-level comment, get its direct replies
		replies, _, err := s.commentRepo.ListRepliesByCommentID(ctx, id, 1, 100)
		if err == nil {
			for _, reply := range replies {
				if reply.ReplyToCommentID == nil || reply.ReplyToCommentID.IsZero() {
					replyUser, err := user.UserService().GetUserByID(ctx, reply.CommenterID, apiKey)
					if err == nil {
						repliedComment := model.RepliedComment{
							ID:               reply.ID,
							PostID:           reply.PostID,
							CommenterID:      reply.CommenterID,
							Content:          reply.Content,
							Likes:            reply.Likes,
							ParentCommentID:  reply.ParentCommentID,
							ReplyToCommentID: reply.ReplyToCommentID,
							TimePin:          reply.TimePin,
							CreatedAt:        reply.CreatedAt,
							UpdatedAt:        reply.UpdatedAt,
							Commenter: model.AuthorBaseInfoDto{
								ID:        replyUser.ID,
								Email:     replyUser.Email,
								FirstName: replyUser.FirstName,
								LastName:  replyUser.LastName,
								Avatar:    replyUser.Avatar,
							},
						}
						isLiked := false
						if userID != "" {
							isLiked, _ = s.commentRepo.IsCommentLiked(ctx, reply.ID, userID)
						}
						repliedComment.Liked = isLiked
						repliedComments = append(repliedComments, repliedComment)
					}
				}
			}
		}
	}

	if userNotification == nil {
		isRead = true
	} else {
		isRead = userNotification.Status == model.NotificationStatusRead
	}

	return &model.CommentReply{
		ID:               commentItem.ID,
		PostID:           commentItem.PostID,
		CommenterID:      commentItem.CommenterID,
		Commenter:        commenter,
		Content:          commentItem.Content,
		Likes:            commentItem.Likes,
		Replies:          repliesCount,
		ParentCommentID:  commentItem.ParentCommentID,
		ReplyToCommentID: commentItem.ReplyToCommentID,
		ReplyToComment:   replyToComment,
		RepliedComments:  repliedComments,
		TimePin:          timePin,
		CreatedAt:        commentItem.CreatedAt,
		UpdatedAt:        commentItem.UpdatedAt,
		Liked:            liked,
		IsRead:           &isRead,
	}, nil
}

func (s *commentService) UpdateComment(ctx context.Context, commentID string, userID string, req *model.UpdateCommentRequest, apiKey string) (*model.CommentReply, error) {
	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return nil, errors.New("invalid comment ID")
	}

	comment, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return nil, errors.New("comment not found")
	}

	if comment.CommenterID != userID {
		return nil, errors.New("unauthorized to perform this action")
	}

	if err := s.commentRepo.UpdateComment(ctx, id, req.Content); err != nil {
		return nil, err
	}

	updatedComment, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	liked, _ := s.commentRepo.IsCommentLiked(ctx, id, userID)

	var timePin *time.Time
	if comment.TimePin != nil && !updatedComment.TimePin.IsZero() {
		timePin = updatedComment.TimePin
	}

	return &model.CommentReply{
		ID:          updatedComment.ID,
		PostID:      updatedComment.PostID,
		CommenterID: updatedComment.CommenterID,
		Content:     updatedComment.Content,
		Likes:       updatedComment.Likes,
		TimePin:     timePin,
		CreatedAt:   updatedComment.CreatedAt,
		UpdatedAt:   updatedComment.UpdatedAt,
		Liked:       liked,
	}, nil
}

func (s *commentService) DeleteComment(ctx context.Context, commentID string, userID string, key string) (model.Comment, error) {
	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return model.Comment{}, errors.New("invalid comment ID")
	}

	comment, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return model.Comment{}, errors.New("comment not found")
	}
	postItem, err := s.postRepo.GetPostByID(ctx, comment.PostID, userID, key)

	if err != nil || postItem == nil {
		if comment.CommenterID != userID {
			return model.Comment{}, errors.New("unauthorized to perform this action")
		}
	}

	if comment.CommenterID != userID && (postItem == nil || postItem.OwnerID != userID) {
		return model.Comment{}, errors.New("unauthorized to perform this action")
	}

	_, err = s.commentRepo.DeleteComment(ctx, id)
	if err != nil {
		return model.Comment{}, errors.New("comment not found")
	}
	cachedTotal, err := s.postRepo.GetPostTotalComments(ctx, comment.PostID)
	if err == nil {
		_ = post.PostCacheService().CacheTotalComments(ctx, postItem.ID, cachedTotal-1)
	}
	return *comment, nil
}

func (s *commentService) ListCommentsByPostID(ctx context.Context, postID string, page, pageSize int, userID string, key string) (*model.CommentListResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}

	comments, totalCount, err := s.commentRepo.ListCommentsByPostID(ctx, id, page, pageSize)
	if err != nil {
		return nil, err
	}

	commentResponses := make([]model.CommentReply, 0, len(comments))
	for _, comment := range comments {
		liked := false
		if userID != "" {
			liked, _ = s.commentRepo.IsCommentLiked(ctx, comment.ID, userID)
		}

		commentData := &model.CommentReply{
			ID:          comment.ID,
			PostID:      comment.PostID,
			CommenterID: comment.CommenterID,
			Content:     comment.Content,
			Likes:       comment.Likes,
			TimePin:     comment.TimePin,
			CreatedAt:   comment.CreatedAt,
			UpdatedAt:   comment.UpdatedAt,
			Liked:       liked,
		}

		if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
			commentData.ParentCommentID = comment.ParentCommentID
		}
		//else {
		//	commentData.ParentCommentID = ""
		//}

		commentResponses = append(commentResponses, *commentData)
	}

	return &model.CommentListResponse{
		Comments:   commentResponses,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (s *commentService) LikeComment(ctx context.Context, commentID string, userID string) (*model.Comment, error) {
	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return &model.Comment{}, errors.New("invalid comment ID")
	}

	cmt, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return &model.Comment{}, errors.New("comment not found")
	}

	commentLike := &model.CommentLike{
		CommentID: id,
		UserID:    userID,
	}

	_, err = s.commentRepo.LikeComment(ctx, commentLike)
	if err != nil {
		return &model.Comment{}, err
	}

	return cmt, nil
}

func (s *commentService) UnlikeComment(ctx context.Context, commentID string, userID string) (*model.Comment, error) {
	id, err := bson.ObjectIDFromHex(commentID)
	if err != nil {
		return &model.Comment{}, errors.New("invalid comment ID")
	}

	cmt, err := s.commentRepo.GetCommentByID(ctx, id)
	if err != nil {
		return &model.Comment{}, errors.New("comment not found")
	}

	_, err = s.commentRepo.UnlikeComment(ctx, id, userID)
	if err != nil {
		return &model.Comment{}, err
	}
	return cmt, nil
}

func (s *commentService) GetPinnedCommentByPostID(ctx context.Context, postID string, userID string, key string) (*model.CommentReply, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}

	comment, err := s.commentRepo.GetPinnedCommentByPostID(ctx, id)
	if err != nil {
		return nil, err
	}

	if comment == nil {
		return nil, nil
	}

	liked := false
	if userID != "" {
		liked, _ = s.commentRepo.IsCommentLiked(ctx, comment.ID, userID)
	}

	var timePin *time.Time
	if comment.TimePin != nil && !comment.TimePin.IsZero() {
		timePin = comment.TimePin
	}

	return &model.CommentReply{
		ID:          comment.ID,
		PostID:      comment.PostID,
		CommenterID: comment.CommenterID,
		Content:     comment.Content,
		Likes:       comment.Likes,
		TimePin:     timePin,
		CreatedAt:   comment.CreatedAt,
		UpdatedAt:   comment.UpdatedAt,
		Liked:       liked,
	}, nil
}

func (s *commentService) CreateCommentTree(ctx context.Context, req *vo.CreateCommentTreeRequest) error {
	id, err := bson.ObjectIDFromHex(req.PostID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	// allow parent comment ID is empty
	var parentCommentID *bson.ObjectID
	if req.ParentCommentID != "" {
		parentCommentIDObj, errParse := bson.ObjectIDFromHex(req.ParentCommentID)
		if errParse != nil {
			return errors.New("invalid parent comment ID")
		}
		parentCommentID = &parentCommentIDObj
	} else {
		parentCommentID = nil
	}
	createCommentTreeRequest := model.CreateCommentTreeRequest{
		PostID:          id,
		CommenterID:     req.CommenterID,
		Content:         req.Content,
		ParentCommentID: parentCommentID,
	}
	err = s.commentTreeRepo.CreateCommentTree(ctx, &createCommentTreeRequest)
	if err != nil {
		return err
	}
	return nil
}

func (s *commentService) GetCommentTreeByPostID(ctx context.Context, postID string, parentCommentID string) ([]*model.CommentTree, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}
	var parentCommentIDObj bson.ObjectID
	if parentCommentID != "" {
		parentComment, errParse := bson.ObjectIDFromHex(parentCommentID)
		if errParse != nil {
			return nil, errors.New("invalid parent comment ID")
		}
		parentCommentIDObj = parentComment
	} else {
		parentCommentIDObj = bson.ObjectID{}
	}
	return s.commentTreeRepo.GetCommentTreeByPostID(ctx, id, parentCommentIDObj)
}
