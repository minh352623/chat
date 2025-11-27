package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/internal/vo"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type postServiceImpl struct {
	postRepo    repo.IPostRepository
	commentRepo repo.ICommentRepository
}

func (s *postServiceImpl) ListPostsWithCursor(ctx context.Context, cursor string, limit int, userID string, apiKey string) (*model.PostsCursorResponse, error) {
	return s.postRepo.ListPostsWithCursor(ctx, cursor, limit, userID, apiKey)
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

func (s *postServiceImpl) UserReactToPost(ctx context.Context, cursor string, limit int, postID string, apiKey string, userID string) (*model.UserReactToPostCursorResponse, error) {
	return s.postRepo.UserReactToPost(ctx, cursor, limit, postID, apiKey, userID)
}

func (s *postServiceImpl) GetPostCommentsByTreeNodes(ctx context.Context, postID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByID(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}

	return s.commentRepo.ListCommentsByTreeNodes(ctx, id, cursor, limit, userID, key)
}

func (s *postServiceImpl) GetPostComments(ctx context.Context, postID string, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByID(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}

	return s.commentRepo.ListCommentsByPostIDWithCursor(ctx, id, cursor, limit, userID, key)
}

func (s *postServiceImpl) GetPostByID(ctx context.Context, postID string, userID string, apiKey string) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	postItem, err := s.postRepo.GetPostByID(ctx, id, userID, apiKey)
	if err != nil {
		return nil, errors.New("post not found")
	}

	liked := false
	if userID != "" {
		parseID, _ := bson.ObjectIDFromHex(postItem.ID)
		liked, _ = s.postRepo.IsPostLiked(ctx, parseID, userID, apiKey)
	}
	totalComments, _ := s.postRepo.GetPostTotalComments(ctx, id)

	postResponse := model.PostResponse{
		ID:                  postItem.ID,
		Title:               postItem.Title,
		Type:                postItem.Type,
		Info:                postItem.Info,
		Value:               postItem.Value,
		Description:         postItem.Description,
		OwnerID:             postItem.OwnerID,
		Content:             postItem.Content,
		Media:               postItem.Media,
		Sound:               postItem.Sound,
		Likes:               postItem.Likes,
		Tags:                postItem.Tags,
		Status:              postItem.Status,
		Participants:        postItem.Participants,
		IsAllowComment:      postItem.IsAllowComment,
		CreatedAt:           postItem.CreatedAt,
		UpdatedAt:           postItem.UpdatedAt,
		Liked:               liked,
		TotalComments:       int(totalComments),
		TotalUnreadComments: postItem.TotalUnreadComments,
		OldestUnreadComment: postItem.OldestUnreadComment,
	}
	notificationInfo, err := notification.NotificationHandler().GetNotificationByPostID(ctx, id)

	if err == nil {
		postResponse.ScheduledAt = notificationInfo.ScheduledAt
		if notificationInfo.Status != "" {
			postResponse.NotificationStatus = model.NotificationSendStatusSent
		}
	} else {
		postResponse.NotificationStatus = model.NotificationSendStatusSent
	}

	return &postResponse, nil
}

func (s *postServiceImpl) GetPostByIDWithComments(ctx context.Context, postId string, userID string, key string) (*model.PostWithComments, error) {
	var post *model.PostWithComments
	id, err := bson.ObjectIDFromHex(postId)

	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err = s.postRepo.GetPostByIDWithComments(ctx, id, userID, key)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postServiceImpl) CreatePost(ctx context.Context, userID string, req *model.CreatePostRequest, key string) (*model.PostResponse, error) {
	var (
		media    []model.Media
		wg       sync.WaitGroup
		userInfo *vo.UserDto
		userIds  []uuid.UUID
		err      error
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, key)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		global.Logger.Error("Failed to create a new post", zap.Error(err))
		return &model.PostResponse{}, err
	}

	userIds, err = user.UserService().GetUserIdsForNotification(ctx, &req.Conditions, key, userInfo.Email)

	if err != nil {
		global.Logger.Error("Failed to create a new post", zap.Error(err))
		return &model.PostResponse{}, err
	}

	if len(userIds) == 0 {
		return &model.PostResponse{}, errors.New("no user ids found")
	}

	if len(req.Media) > 0 {
		var fileUrls []string
		var images []model.ImageDto

		web3StorageClient := httpclient.NewWeb3StorageClient()
		for _, file := range req.Media {
			if !utils.ValidateBase64Size(file, 10240) {
				return &model.PostResponse{}, fmt.Errorf("media size exceeds limit")
			}
			images = append(images, model.ImageDto{
				Key:    "media" + time.Now().String(),
				Base64: file,
			})
		}
		_, uploadResponse, err := web3StorageClient.UploadFile(&model.UploadFileDto{
			Images: images,
			Tag:    "media",
		})
		if err != nil {
			return &model.PostResponse{}, err
		}

		for _, file := range uploadResponse {
			fileUrls = append(fileUrls, file.Url)
		}

		if len(fileUrls) > 0 {
			for _, fileUrl := range fileUrls {
				media = append(media, model.Media{
					URL:  fileUrl,
					Type: "image",
				})
			}
		}
	}

	postStatus := model.PostStatusPublished

	// Check post status is valid
	if req.Status != "" {
		switch req.Status {
		case model.PostStatusDraft:
			postStatus = model.PostStatusDraft
		case model.PostStatusPublished:
			postStatus = model.PostStatusPublished
		case model.PostStatusPrivate:
			postStatus = model.PostStatusPrivate
		default:
			postStatus = model.PostStatusPublished
		}
	}

	postItem := &model.Post{
		ID:             bson.NewObjectID(),
		OwnerID:        userID,
		Content:        req.Content,
		Media:          media,
		Status:         postStatus,
		Title:          req.Title,
		Type:           req.Type,
		Info:           req.Info,
		Value:          req.Value,
		Description:    req.Content,
		Tags:           req.Tags,
		Participants:   req.Participants,
		IsAllowComment: req.IsAllowComment,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	var participants []string
	for i := range userIds {
		participants = append(participants, userIds[i].String())
	}

	postItem.Participants = participants
	participants = append(participants, userID)

	if req.ScheduledAt == nil {
		postItem.NotificationStatus = model.NotificationSendStatusSent
	} else {
		postItem.NotificationStatus = model.NotificationSendStatusUnsent
		postItem.ScheduledAt = req.ScheduledAt
		postItem.Status = model.PostStatusArchived
	}

	postItem.Participants = append(postItem.Participants, userInfo.Role.Slug)

	if err := s.postRepo.CreatePost(ctx, postItem); err != nil {
		return nil, err
	}

	notificationID, err := notification.NotificationService().CreatePostNotification(context.Background(), postItem, participants, req.ScheduledAt)

	if err != nil {
		global.Logger.Error("CreatePostNotification", zap.Error(err))
	}

	if req.ScheduledAt == nil {
		// Conditions
		go func() {
			// err = notification.NotificationHandler().DashboardSendNotification(model.DashboardNotificationDto{
			// 	Title:       req.Title,
			// 	Icon:        nil,
			// 	Bell:        &req.Sound,
			// 	Type:        string(req.Type),
			// 	ScheduledAt: nil,
			// 	Recipient: model.NotificationRecipientDto{
			// 		DepartmentSlugs: []string{},
			// 		MajorSlugs:      []string{},
			// 		ClassSlugs:      []string{},
			// 		StudentIds:      userIds,
			// 		CohortSlugs:     []string{},
			// 	},
			// 	Message: req.Content,
			// })
			// if err != nil {
			// 	global.Logger.Error("DashboardSendNotification", zap.Error(err))
			// 	return
			// }

			for _, userId := range userIds {
				// err := notification.NotificationHandler().SendNotification(notificationTypes.NotificationData{
				// 	ChannelName: userId.String(),
				// 	EventName:   string(req.Type),
				// 	Title:       req.Title,
				// 	Message: notificationTypes.SendNotificationMessage{
				// 		Data:    nil,
				// 		Message: req.Content,
				// 	},
				// })
				_, err := notification.NotificationHandler().SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
					SubscriberIDs: []uuid.UUID{userId},
					Title:         req.Title,
					Body:          req.Content,
				})
				if err != nil {
					global.Logger.Error("Failed to send notification", zap.Error(err))
				}
			}
			err = post.PostNotificationService().SendPostNotifications(ctx, postItem, key, notificationID)
			if err != nil {
				global.Logger.Error("Failed to send post notification", zap.Error(err))
			}
		}()
	}

	return &model.PostResponse{
		ID:                 postItem.ID.Hex(),
		Title:              postItem.Title,
		Type:               postItem.Type,
		Info:               postItem.Info,
		Value:              postItem.Value,
		Description:        req.Description,
		OwnerID:            postItem.OwnerID,
		Content:            postItem.Content,
		Media:              postItem.Media,
		Likes:              postItem.Likes,
		Tags:               postItem.Tags,
		Status:             postItem.Status,
		Participants:       postItem.Participants,
		IsAllowComment:     postItem.IsAllowComment,
		CreatedAt:          postItem.CreatedAt,
		UpdatedAt:          postItem.UpdatedAt,
		NotificationStatus: postItem.NotificationStatus,
		ScheduledAt:        postItem.ScheduledAt,
		Liked:              false,
	}, nil

}

func (s *postServiceImpl) GetPost(ctx context.Context, postID string, userID string, key string) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	post, err := s.postRepo.GetPostByIDWithComments(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}

	liked := false
	if userID != "" {
		liked, _ = s.postRepo.IsPostLiked(ctx, id, userID, key)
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

func (s *postServiceImpl) UpdatePost(ctx context.Context, postID string, userID string, req *model.UpdatePostRequest, key string) (*model.PostResponse, error) {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	postItem, err := s.postRepo.GetPostByID(ctx, id, userID, key)
	if err != nil {
		return nil, errors.New("post not found")
	}
	if req.ScheduledAt != nil {
		// Check time must be in the future
		if req.ScheduledAt.Before(time.Now()) {
			return nil, errors.New("scheduled time must be in the future")
		}
		// Check if post is sent
		if postItem.NotificationStatus == model.NotificationSendStatusSent {
			return nil, errors.New("post is sent")
		}
		postItem.ScheduledAt = req.ScheduledAt
	}

	// Check post status is valid
	if req.Status != "" {
		switch req.Status {
		case model.PostStatusDraft:
			postItem.Status = model.PostStatusDraft
			// Check if post is sent
			if postItem.NotificationStatus == model.NotificationSendStatusSent {
				return nil, errors.New("post is sent")
			}
		case model.PostStatusPublished:
			postItem.Status = model.PostStatusPublished
		case model.PostStatusPrivate:
			postItem.Status = model.PostStatusPrivate
		case model.PostStatusArchived:
			postItem.Status = model.PostStatusArchived
			// Check if post is sent
			if postItem.NotificationStatus == model.NotificationSendStatusSent {
				return nil, errors.New("post is sent")
			}
		default:
			postItem.Status = model.PostStatusPublished
		}
	}

	if postItem.OwnerID != userID {
		return nil, errors.New("unauthorized to perform this action")
	}

	if err := s.postRepo.UpdatePost(ctx, id, req, userID); err != nil {
		return nil, err
	}

	updatedPost, err := s.postRepo.GetPostByID(ctx, id, userID, key)
	if err != nil {
		return nil, err
	}

	if cacheErr := post.PostCacheService().CachePost(ctx, postID, updatedPost); cacheErr != nil {
		global.Logger.Error("CachePost", zap.Error(cacheErr))
	}

	return updatedPost, err
}

func (s *postServiceImpl) DeletePost(ctx context.Context, postID string, userID string, key string) error {
	parsedID, err := bson.ObjectIDFromHex(postID)

	if err != nil {
		return errors.New("post not found")
	}

	postResponse, err := s.postRepo.GetPostRawByID(ctx, parsedID)
	if err != nil {
		return errors.New("post not found")
	}

	var (
		ownerInfo *vo.UserDto
		userInfo  *vo.UserDto
		wg        sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, key)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		ownerInfo, err = user.UserService().GetUserByID(ctx, postResponse.OwnerID, key)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if ownerInfo.Role.Slug != userInfo.Role.Slug {
		return errors.New("unauthorized to perform this action")
	}

	return s.postRepo.DeletePost(ctx, *postResponse, userID)
}

func (s *postServiceImpl) ListPosts(ctx context.Context, req vo.ListPostReq, userID string, apiKey string, roleSlug string) (*model.PostListResponse, error) {
	listPosts, err := s.postRepo.ListPosts(ctx, req, userID, apiKey, roleSlug)

	if err != nil {
		return nil, err
	}

	return &listPosts, nil
}

func (s *postServiceImpl) ListPostsByAdmin(ctx context.Context, req vo.ListPostReq, userID string, key string) (*model.PostListResponse, error) {
	userInfo, err := user.UserService().GetUserByID(ctx, userID, key)
	if err != nil {
		return nil, errors.New("userInfo not found")
	}
	listPostReq := vo.ListPostReq{
		Cursor:       req.Cursor,
		Limit:        req.Limit,
		Search:       req.Search,
		Participants: []string{userInfo.Role.Slug},
		Types:        req.Types,
		Status:       req.Status,
		FromDate:     req.FromDate,
		ToDate:       req.ToDate,
		IsAll:        req.IsAll,
	}
	listPosts, err := s.postRepo.ListPosts(ctx, listPostReq, userID, key, userInfo.Role.Slug)
	if err != nil {
		return nil, err
	}

	postResponses := make([]model.PostResponse, 0, len(listPosts.Posts))
	for _, postItem := range listPosts.Posts {
		var (
			postResponse          model.PostResponse
			totalComments         int64
			totalUnreadComments   int64
			oldestUnreadCommentID string
			//cachedData            map[string]interface{}
		)
		//err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, postItem.ID, &cachedData, userInfo.RoleID.String())

		//if _, ok := cachedData["total_unread_comment"]; !ok {
		totalUnreadComments, oldestUnreadCommentID, _ = s.commentRepo.CountUnreadComments(ctx, postItem.ID, userID, userInfo.Role.Slug)
		//post.PostCacheService().CacheTotalUnreadComments(ctx, postItem.ID, map[string]interface{}{"total_unread_comment": totalUnreadComments, "oldest_unread_comment": oldestUnreadCommentID}, userInfo.RoleID.String())
		//} else {
		//	totalUnreadComments = int64(cachedData["total_unread_comment"].(float64))
		//	oldestUnreadCommentID = cachedData["oldest_unread_comment"].(string)
		//}

		err = post.PostCacheService().GetCachedPost(ctx, postItem.ID, &postResponse)

		if err == nil {
			err = post.PostCacheService().GetCachedTotalComments(ctx, postItem.ID, &totalComments)
			if err != nil {
				parseId, _ := bson.ObjectIDFromHex(postItem.ID)
				totalComments, _ = s.postRepo.GetPostTotalComments(ctx, parseId)
			}
			postResponse.TotalComments = int(totalComments)
			postResponse.TotalUnreadComments = totalUnreadComments
			postResponse.OldestUnreadComment = &oldestUnreadCommentID
			postResponses = append(postResponses, postResponse)
			continue
		} else {
			liked := false
			if userID != "" {
				parseID, _ := bson.ObjectIDFromHex(postItem.ID)
				liked, _ = s.postRepo.IsPostLiked(ctx, parseID, userID, key)
			}
			postID, _ := bson.ObjectIDFromHex(postItem.ID)
			totalComments, _ = s.postRepo.GetPostTotalComments(ctx, postID)
			postResponse = model.PostResponse{
				ID:                  postItem.ID,
				Title:               postItem.Title,
				Type:                postItem.Type,
				TotalUnreadComments: totalUnreadComments,
				OldestUnreadComment: &oldestUnreadCommentID,
				Info:                postItem.Info,
				Value:               postItem.Value,
				Description:         postItem.Description,
				OwnerID:             postItem.OwnerID,
				Content:             postItem.Content,
				Media:               postItem.Media,
				Sound:               postItem.Sound,
				Likes:               postItem.Likes,
				Tags:                postItem.Tags,
				Status:              postItem.Status,
				Participants:        postItem.Participants,
				IsAllowComment:      postItem.IsAllowComment,
				CreatedAt:           postItem.CreatedAt,
				UpdatedAt:           postItem.UpdatedAt,
				Liked:               liked,
				TotalComments:       int(totalComments),
			}
			notificationItem, err := notification.NotificationHandler().GetNotificationByPostID(ctx, postID)

			if err == nil {
				postResponse.ScheduledAt = notificationItem.ScheduledAt
				if notificationItem.Status != "" {
					postResponse.NotificationStatus = model.NotificationSendStatusSent
				}
			} else {
				postResponse.NotificationStatus = model.NotificationSendStatusSent
			}

			postResponses = append(postResponses, postResponse)
			if cacheErr := post.PostCacheService().CachePost(ctx, postID.Hex(), postResponse); cacheErr != nil {
				global.Logger.Error("CachePost", zap.Error(cacheErr))
			}
		}
	}

	return &model.PostListResponse{
		Posts:      postResponses,
		TotalCount: int64(len(postResponses)),
		NextCursor: listPosts.NextCursor,
		HasNext:    listPosts.HasNext,
	}, nil
}

func (s *postServiceImpl) LikePost(ctx context.Context, postID string, userID string, key string) error {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostByID(ctx, id, userID, key)
	if err != nil {
		return errors.New("post not found")
	}

	postLike := &model.PostLike{
		PostID: id,
		UserID: userID,
	}

	return s.postRepo.LikePost(ctx, postLike, key)
}

func (s *postServiceImpl) UnlikePost(ctx context.Context, postID string, userID string, key string) error {
	id, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return errors.New("invalid post ID")
	}

	_, err = s.postRepo.GetPostRawByID(ctx, id)
	if err != nil {
		return errors.New("post not found")
	}

	return s.postRepo.UnlikePost(ctx, id, userID, key)
}
