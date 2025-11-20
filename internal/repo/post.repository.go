package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"ecom/pkg/pagination"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

const (
	postCollection     = "posts"
	postLikeCollection = "post_likes"
)

type IPostRepository interface {
	ListPostsWithCursor(ctx context.Context, cursor string, limit int, userID string, apiKey string) (*model.PostsCursorResponse, error)
	CreatePost(ctx context.Context, post *model.Post) error
	GetPostByIDWithComments(ctx context.Context, id bson.ObjectID, userID string, key string) (*model.PostWithComments, error)
	GetPostByID(ctx context.Context, postID bson.ObjectID, userID string, apiKey string) (*model.PostResponse, error)
	GetPostRawByID(ctx context.Context, postID bson.ObjectID) (*model.Post, error)
	UpdatePost(ctx context.Context, id bson.ObjectID, update *model.UpdatePostRequest, userID string) error
	DeletePost(ctx context.Context, postResponse model.PostResponse, userID string) error
	ListPosts(ctx context.Context, req vo.ListPostReq, userID string, apiKey string, roleSlug string) (model.PostListResponse, error)
	LikePost(ctx context.Context, postLike *model.PostLike, apiKey string) error
	UnlikePost(ctx context.Context, postID bson.ObjectID, userID string, key string) error
	IsPostLiked(ctx context.Context, postID bson.ObjectID, userID string, apiKey string) (bool, error)
	GetPostLikes(ctx context.Context, postID primitive.ObjectID) (int64, error)
	GetPostTotalComments(ctx context.Context, postID bson.ObjectID) (int64, error)
	UserReactToPost(ctx context.Context, cursor string, limit int, postID string, apiKey string, userID string) (*model.UserReactToPostCursorResponse, error)
}

type postRepository struct {
	db          *mongo.Database
	commentRepo ICommentRepository
}

func (r *postRepository) GetPostTotalComments(ctx context.Context, postID bson.ObjectID) (int64, error) {
	//var cachedTotalComments int64
	//err := post.PostCacheService().GetCachedTotalComments(ctx, postID.Hex(), &cachedTotalComments)
	//if err == nil {
	//	return cachedTotalComments, err
	//} else {
	//	return count, err
	//}
	count, err := r.db.Collection(commentCollection).CountDocuments(ctx, bson.M{"post_id": postID})
	if err == nil {
		_ = post.PostCacheService().CacheTotalComments(ctx, postID.Hex(), count)
	}
	return count, nil
}

func NewPostRepo(db *mongo.Database, commentRepo ICommentRepository) IPostRepository {
	return &postRepository{
		db:          db,
		commentRepo: commentRepo,
	}
}

func (r *postRepository) UserReactToPost(ctx context.Context, cursor string, limit int, postID string, apiKey string, userID string) (*model.UserReactToPostCursorResponse, error) {
	var (
		res          *model.UserReactToPostCursorResponse
		reactedUsers []model.UserReactToPost
		postLikes    []model.PostLike
		err          error
		//wg          sync.WaitGroup
		cursorDb *mongo.Cursor
		//userReacts  []model.AuthorBaseInfoDto
		//totalReacts int64
	)
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	parsePostID, err := bson.ObjectIDFromHex(postID)
	filterPostReacts := bson.M{"post_id": bson.M{"$eq": parsePostID}}
	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	filter := pagination.BuildCursorFilter(cursorInfo, filterPostReacts)

	opts := options.Find().
		SetSort(bson.D{{"created_at", -1}, {"_id", -1}}).
		SetLimit(int64(limit + 1))

	cursorDb, err = r.db.Collection(postLikeCollection).Find(ctx, filter, opts)

	if err != nil {
		return nil, err
	}

	defer cursorDb.Close(ctx)

	if err = cursorDb.All(ctx, &postLikes); err != nil {
		return nil, err
	}

	hasNext := len(postLikes) > limit
	if hasNext {
		postLikes = postLikes[:limit]
	}

	var nextCursor string
	if hasNext && len(postLikes) > 0 {
		lastReacted := postLikes[len(postLikes)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastReacted.ID,
			CreatedAt: lastReacted.CreatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	for _, react := range postLikes {
		userReact, err := user.UserService().GetUserByID(ctx, react.UserID, apiKey)
		if err == nil {
			reactedUsers = append(reactedUsers, model.UserReactToPost{
				ReactedAtTime: react.CreatedAt,
				AuthorBaseInfoDto: model.AuthorBaseInfoDto{
					ID:        userReact.ID,
					Email:     userReact.Email,
					FirstName: userReact.FirstName,
					LastName:  userReact.LastName,
					Avatar:    userReact.Avatar,
				},
			})
		}
	}

	res = &model.UserReactToPostCursorResponse{
		Users:      reactedUsers,
		TotalCount: int64(len(reactedUsers)),
		HasNext:    hasNext,
		NextCursor: nextCursor,
	}

	return res, nil
}

func (r *postRepository) GetPostRawByID(ctx context.Context, postID bson.ObjectID) (*model.Post, error) {
	var post model.Post

	err := r.db.Collection(postCollection).FindOne(ctx, bson.M{"_id": postID}).Decode(&post)
	if err != nil {
		return nil, err
	}

	if post.Status == model.PostStatusDeleted {
		return nil, errors.New("post was deleted")
	}

	return &post, nil
}

func (r *postRepository) ListPostsWithCursor(ctx context.Context, cursor string, limit int, userID string, key string) (*model.PostsCursorResponse, error) {
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	var (
		wg         sync.WaitGroup
		err        error
		cursorDb   *mongo.Cursor
		posts      []model.PostInfo
		totalPosts int64
	)
	filterPosts := bson.M{"$or": []bson.M{
		bson.M{"$or": []bson.M{
			bson.M{"owner_id": userID},
			bson.M{"participants": bson.M{"$in": []string{userID}}},
			bson.M{"status": bson.M{"$eq": model.PostStatusPublished}},
		}},
	}}
	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	filter := pagination.BuildCursorFilter(cursorInfo, filterPosts)
	opts := options.Find().
		SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).
		SetLimit(int64(limit + 1))
	wg.Add(2)
	go func() {
		defer wg.Done()
		cursorDb, err = r.db.Collection(postCollection).Find(ctx, bson.M{"$and": []bson.M{
			filter,
		}}, opts)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		totalPosts, err = r.db.Collection(postCollection).CountDocuments(ctx, bson.M{"$or": []bson.M{
			bson.M{"owner_id": userID},
			bson.M{"$and": []bson.M{
				bson.M{"$or": []bson.M{
					bson.M{"participants": bson.M{"$in": []string{userID}}},
					bson.M{"status": bson.M{"$eq": model.PostStatusPublished}},
				}},
				bson.M{"notification_status": bson.M{"$ne": model.NotificationSendStatusSent}},
			}},
			bson.M{"$and": []bson.M{
				bson.M{"owner_id": userID},
				bson.M{"notification_status": bson.M{"$ne": model.NotificationSendStatusUnsent}},
			}},
		}})
		if err != nil {
			return
		}
	}()
	wg.Wait()
	defer func(cursorDb *mongo.Cursor, ctx context.Context) {
		err := cursorDb.Close(ctx)
		if err != nil {
			return
		}
	}(cursorDb, ctx)

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	if err = cursorDb.All(ctx, &posts); err != nil {
		return nil, err
	}

	for _, post := range posts {
		liked := false
		if userID != "" {
			liked, _ = r.IsPostLiked(ctx, post.ID, userID, key)
		}
		totalComments, _ := r.GetPostTotalComments(ctx, post.ID)
		post.TotalComments = int(totalComments)
		post.Liked = liked
		var postNoti model.Notification
		err = r.db.Collection(notificationsCollection).FindOne(ctx, bson.M{"_id": post.ID}).Decode(&postNoti)
		if err == nil {
			var userNoti model.UserNotification
			err = r.db.Collection(userNotificationsCollection).FindOne(ctx, bson.M{"post_id": postNoti.ID, "user_id": userID}).Decode(&userNoti)
			if err == nil {
				post.IsRead = userNoti.Status == model.NotificationStatusRead
			}
		}
	}
	hasNext := len(posts) > limit
	if hasNext {
		posts = posts[:limit]
	}

	var nextCursor string
	if hasNext && len(posts) > 0 {
		lastPost := posts[len(posts)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastPost.ID,
			CreatedAt: lastPost.UpdatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	return &model.PostsCursorResponse{
		Posts:      posts,
		TotalCount: totalPosts,
		HasNext:    hasNext,
		NextCursor: nextCursor,
	}, nil
}

func (r *postRepository) CreatePost(ctx context.Context, post *model.Post) error {
	if post.ID.IsZero() {
		post.ID = bson.NewObjectID()
	}
	post.Likes = 0

	if post.Media == nil {
		post.Media = []model.Media{}
	}
	if post.Tags == nil {
		post.Tags = []string{}
	}

	_, err := r.db.Collection(postCollection).InsertOne(ctx, post)
	return err
}

func (r *postRepository) GetPostByID(ctx context.Context, id bson.ObjectID, userId string, apiKey string) (*model.PostResponse, error) {
	var (
		rawPost             model.Post
		userInfo            *vo.UserDto
		wg                  sync.WaitGroup
		err                 error
		countUnreadMessage  int64
		oldestUnreadMessage string
		totalComments       int64
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userId, apiKey)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		err = r.db.Collection(postCollection).FindOne(ctx, bson.M{"_id": id, "status": bson.M{"$ne": model.PostStatusDeleted}, "approving_status": bson.M{"$nin": []model.ReelApprovingStatus{model.ReelApprovingStatusPending, model.ReelApprovingStatusRejected}}}).Decode(&rawPost)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}
	isView := false

	if rawPost.Type == model.PostReelType {
		isView = true
	} else {
		for _, participant := range rawPost.Participants {
			if participant == userId || (userInfo != nil && participant == userInfo.Role.Slug) {
				isView = true
				break
			}
		}
	}

	if rawPost.OwnerID == userId {
		isView = true
	}

	if !isView {
		return nil, fmt.Errorf("post not found")
	}

	liked := false
	liked, _ = r.IsPostLiked(ctx, id, userId, apiKey)

	wg.Add(2)
	go func() {
		defer wg.Done()
		totalComments, err = r.GetPostTotalComments(ctx, id)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		//var cachedData map[string]interface{}
		//err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, rawPost.ID.Hex(), &cachedData, userInfo.RoleID.String())
		//if err != nil {
		//	return
		//}
		totalUnreadComments, oldestUnreadCommentID, err := r.commentRepo.CountUnreadComments(ctx, rawPost.ID.Hex(), userId, userInfo.Role.Slug)

		if err != nil {
			return
		}

		countUnreadMessage = totalUnreadComments
		oldestUnreadMessage = oldestUnreadCommentID
	}()
	wg.Wait()

	postItem := &model.PostResponse{
		ID:                  rawPost.ID.Hex(),
		Title:               rawPost.Title,
		Type:                rawPost.Type,
		Info:                rawPost.Info,
		Value:               rawPost.Value,
		Description:         rawPost.Description,
		OwnerID:             rawPost.OwnerID,
		Content:             rawPost.Content,
		Media:               rawPost.Media,
		Sound:               rawPost.Sound,
		Likes:               rawPost.Likes,
		Tags:                rawPost.Tags,
		Status:              rawPost.Status,
		Participants:        rawPost.Participants,
		IsAllowComment:      rawPost.IsAllowComment,
		CreatedAt:           rawPost.CreatedAt,
		UpdatedAt:           rawPost.UpdatedAt,
		Liked:               liked,
		TotalComments:       int(totalComments),
		TotalUnreadComments: countUnreadMessage,
		OldestUnreadComment: &oldestUnreadMessage,
	}

	notificationItem, err := notification.NotificationHandler().GetNotificationByPostID(ctx, id)

	if err == nil {
		postItem.ScheduledAt = notificationItem.ScheduledAt
		if notificationItem.Status == "" {
			postItem.NotificationStatus = model.NotificationSendStatusSent
		}
	} else {
		postItem.NotificationStatus = model.NotificationSendStatusSent
	}

	return postItem, nil
}

func (r *postRepository) GetPostByIDWithComments(ctx context.Context, id bson.ObjectID, userID string, key string) (*model.PostWithComments, error) {
	var (
		wg            sync.WaitGroup
		post          model.PostWithComments
		pinnedComment *model.CommentReply
		err           error
	)

	wg.Add(3)
	go func() {
		defer wg.Done()
		rawPost, err := r.GetPostByID(ctx, id, userID, key)
		if err != nil {
			return
		}

		postId, err := bson.ObjectIDFromHex(rawPost.ID)
		if err != nil {
			return
		}

		post.Post = model.Post{
			ID:             postId,
			Title:          rawPost.Title,
			Type:           rawPost.Type,
			Description:    rawPost.Description,
			OwnerID:        rawPost.OwnerID,
			Content:        rawPost.Content,
			Media:          rawPost.Media,
			Likes:          rawPost.Likes,
			Tags:           rawPost.Tags,
			Status:         rawPost.Status,
			Participants:   rawPost.Participants,
			IsAllowComment: rawPost.IsAllowComment,
			CreatedAt:      rawPost.CreatedAt,
			UpdatedAt:      rawPost.UpdatedAt,
		}
	}()
	go func() {
		defer wg.Done()
		commentsResponse, err := r.commentRepo.ListCommentsByPostIDWithCursor(ctx, id, "", 50, userID, key)
		if err != nil {
			post.Comments = []model.CommentReply{}
		} else {
			post.Comments = commentsResponse.Comments
		}
	}()
	go func() {
		defer wg.Done()
		pinnedComment, err = r.commentRepo.GetPinnedCommentByPostID(ctx, id)
		if err != nil {
			return
		}
		if pinnedComment != nil {
			pinnedComment.Liked = pinnedComment.CommenterID == userID
		}
	}()
	wg.Wait()

	if len(post.Comments) > 0 {
		if pinnedComment != nil {
			index := -1
			for i, comment := range post.Comments {
				if comment.ID == pinnedComment.ID {
					post.Comments[i] = *pinnedComment
					index = i
					break
				}
			}
			if index > -1 {
				post.Comments = append(post.Comments[:index], post.Comments[index+1:]...)
			}
			post.Comments = append([]model.CommentReply{*pinnedComment}, post.Comments...)
		}
	}

	return &post, nil
}

func (r *postRepository) UpdatePost(ctx context.Context, id bson.ObjectID, update *model.UpdatePostRequest, userID string) error {
	updateDoc := bson.M{"updated_at": time.Now()}

	if update.Content != "" {
		updateDoc["content"] = update.Content
	}

	if update.Status != "" {
		var postStatus model.PostStatus
		// Check post status is valid
		switch update.Status {
		case model.PostStatusDraft:
			postStatus = model.PostStatusDraft
			break
		case model.PostStatusPublished:
			postStatus = model.PostStatusPublished
			break
		case model.PostStatusPrivate:
			postStatus = model.PostStatusPrivate
			break
		case model.PostStatusArchived:
			postStatus = model.PostStatusArchived
			break
		default:
			return errors.New("invalid post status")
		}
		updateDoc["status"] = postStatus
	}

	if len(update.Media) > 0 {
		updateDoc["media"] = update.Media
	}

	updateDoc["updated_by"] = userID
	updateDoc["updated_at"] = time.Now()

	_, err := r.db.Collection(postCollection).UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updateDoc},
	)
	return err
}

func (r *postRepository) DeletePost(ctx context.Context, postResponse model.PostResponse, userID string) error {
	id := postResponse.ID
	objectId, err := bson.ObjectIDFromHex(id)

	if err != nil {
		return err
	}

	var (
		wg       sync.WaitGroup
		postNoti *model.Notification
	)

	_ = r.db.Collection(notificationsCollection).FindOne(ctx, bson.M{"post_id": objectId}).Decode(&postNoti)

	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err = r.db.Collection(postCollection).UpdateOne(ctx, bson.M{"_id": objectId}, bson.M{"$set": bson.M{"status": model.PostStatusDeleted, "updated_by": userID, "updated_at": time.Now()}})
		if err != nil {
			return
		}
		postResponse.Status = model.PostStatusDeleted

		if cacheErr := post.PostCacheService().CachePost(ctx, id, postResponse); cacheErr != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		_, err = r.db.Collection(notificationsCollection).UpdateOne(ctx, bson.M{"post_id": objectId}, bson.M{"$set": bson.M{"status": model.NotificationSendStatusDeleted}})

		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return err
	}

	return nil
}

func (r *postRepository) ListPosts(ctx context.Context, req vo.ListPostReq, userID string, key string, roleSlug string) (model.PostListResponse, error) {
	var (
		err           error
		filter        bson.M
		fromDate      time.Time
		toDate        time.Time
		posts         []model.Post
		postsResponse []model.PostResponse
		nextCursor    string
		wg            sync.WaitGroup
	)

	if req.Limit == 0 {
		req.Limit = 10
	}

	cursorInfo, err := pagination.DecodeCursor(req.Cursor)
	if err != nil {
		return model.PostListResponse{}, fmt.Errorf("invalid cursor: %w", err)
	}

	rulers := []bson.M{}

	if len(req.Types) > 0 {
		rulers = append(rulers, bson.M{"$and": []bson.M{{"type": bson.M{"$in": req.Types}, "owner_id": bson.M{"$eq": roleSlug}}}})
	}

	if len(req.Status) > 0 {
		filterByStatus := []bson.M{
			bson.M{"status": bson.M{"$in": req.Status}},
		}

		for _, postStatus := range req.Status {
			if postStatus == model.PostStatusDraft || postStatus == model.PostStatusPrivate || postStatus == model.PostStatusArchived {
				filterByStatus = append(filterByStatus, bson.M{"owner_id": bson.M{"$eq": roleSlug}})
				break
			}
		}
		rulers = append(rulers, bson.M{"$and": filterByStatus})
	}

	if len(req.Participants) > 0 {
		rulers = append(rulers, bson.M{"participants": bson.M{"$in": req.Participants}})
	}

	if req.Search != "" {
		rulers = append(rulers, bson.M{"$text": bson.M{"$search": req.Search}})
	}

	if req.FromDate != "" {
		fromDate, err = time.Parse("2006-01-02", req.FromDate)
		if err != nil {
			return model.PostListResponse{}, fmt.Errorf("invalid from_date format, expected YYYY-MM-DD")
		}
	} else {
		//fromDate = time.Now()
	}

	if req.ToDate != "" {
		toDate, err = time.Parse("2006-01-02", req.ToDate)
		if err != nil {
			return model.PostListResponse{}, fmt.Errorf("invalid to_date format, expected YYYY-MM-DD")
		}
	} else {
		//toDate = time.Now()
	}

	if req.FromDate != "" || req.ToDate != "" {
		if toDate.Before(fromDate) {
			return model.PostListResponse{}, fmt.Errorf("to_date must be greater than or equal to from_date")
		}
		rulers = append(rulers, bson.M{"created_at": bson.M{"$gte": fromDate, "$lte": toDate}})
	}

	opts := options.Find().
		SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).
		SetLimit(int64(req.Limit + 1))

	if len(rulers) == 0 {
		rulers = append(rulers, bson.M{"$or": append([]bson.M{}, []bson.M{{"owner_id": bson.M{"$eq": roleSlug}}, bson.M{"participants": bson.M{"$in": []string{roleSlug}}}}...)})
	}
	if (len(req.Types) == 0 || req.Types[0] == "all" || req.Types[0] == "") && len(req.Status) == 0 {
		filter = bson.M{"$or": append(rulers, bson.M{"owner_id": bson.M{"$eq": roleSlug}})}
	} else {
		filter = bson.M{"$and": append([]bson.M{}, rulers...)}
	}

	filter = bson.M{"$and": append([]bson.M{}, filter, bson.M{"status": bson.M{"$ne": model.PostStatusDeleted}})}

	filter = pagination.BuildCursorFilter(cursorInfo, filter)

	global.Logger.Info("filter", zap.Any("filter", filter))

	cursor, err := r.db.Collection(postCollection).Find(ctx, filter, opts)
	if err != nil {
		return model.PostListResponse{}, err
	}

	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			return
		}
	}(cursor, ctx)

	if err = cursor.All(ctx, &posts); err != nil {
		return model.PostListResponse{}, err
	}

	hasNext := len(posts) > req.Limit
	if hasNext {
		posts = posts[:req.Limit]
	}

	if hasNext && len(posts) > 0 {
		lastPost := posts[len(posts)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastPost.ID,
			CreatedAt: lastPost.UpdatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	for _, postItem := range posts {
		var (
			totalComment int64
			isLike       bool
		)

		wg.Add(2)
		go func() {
			defer wg.Done()
			totalComment, _ = r.db.Collection(commentCollection).CountDocuments(ctx, bson.M{"post_id": postItem.ID})
		}()
		go func() {
			defer wg.Done()
			isLike, _ = r.IsPostLiked(ctx, postItem.ID, userID, key)
		}()
		wg.Wait()

		postsResponse = append(postsResponse, model.PostResponse{
			ID:             postItem.ID.Hex(),
			Title:          postItem.Title,
			Type:           postItem.Type,
			Info:           postItem.Info,
			Value:          postItem.Value,
			Description:    postItem.Description,
			OwnerID:        postItem.OwnerID,
			Content:        postItem.Content,
			Media:          postItem.Media,
			Sound:          postItem.Sound,
			Likes:          postItem.Likes,
			TotalComments:  int(totalComment),
			Tags:           postItem.Tags,
			Status:         postItem.Status,
			Liked:          isLike,
			CreatedAt:      postItem.CreatedAt,
			UpdatedAt:      postItem.UpdatedAt,
			Participants:   postItem.Participants,
			IsAllowComment: postItem.IsAllowComment,
		})
	}

	return model.PostListResponse{
		Posts:      postsResponse,
		HasNext:    hasNext,
		NextCursor: nextCursor,
	}, nil
}

func (r *postRepository) LikePost(ctx context.Context, postLike *model.PostLike, key string) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	postLike.CreatedAt = time.Now()
	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"post_id": postLike.PostID,
			"user_id": postLike.UserID,
		},
	)
	if err != nil {
		return err
	}

	if count > 0 {
		_ = post.PostCacheService().CacheIsLikedPost(ctx, postLike.PostID.Hex(), postLike.UserID, true)
		return nil
	}

	postLike.CreatedAt = time.Now()
	_, err = r.db.Collection(postLikeCollection).InsertOne(ctx, postLike)
	if err != nil {
		return err
	}

	_, err = r.db.Collection(postCollection).UpdateOne(
		ctx,
		bson.M{"_id": postLike.PostID},
		bson.M{"$inc": bson.M{"likes": 1}},
	)

	_ = post.PostCacheService().CacheIsLikedPost(ctx, postLike.PostID.Hex(), postLike.UserID, true)
	postItem, err := r.GetPostByID(ctx, postLike.PostID, postLike.UserID, key)
	if err == nil {
		_ = post.PostCacheService().CachePost(ctx, postLike.PostID.Hex(), postItem)
	}
	return err
}

func (r *postRepository) UnlikePost(ctx context.Context, postID bson.ObjectID, userID string, key string) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	result, err := r.db.Collection(postLikeCollection).DeleteOne(
		ctx,
		bson.M{
			"post_id": postID,
			"user_id": userID,
		},
	)
	if err != nil {
		return err
	}

	if result.DeletedCount > 0 {
		_, err = r.db.Collection(postCollection).UpdateOne(
			ctx,
			bson.M{"_id": postID},
			bson.M{"$inc": bson.M{"likes": -1}},
		)
		if err != nil {
			return err
		}
	}

	err = post.PostCacheService().CacheIsLikedPost(ctx, postID.Hex(), userID, false)
	if err == nil {
		postItem, _ := r.GetPostByID(ctx, postID, userID, key)
		_ = post.PostCacheService().CachePost(ctx, postID.Hex(), postItem)
	}
	return err
}

func (r *postRepository) IsPostLiked(ctx context.Context, postID bson.ObjectID, userID string, key string) (bool, error) {
	var isLiked bool
	err := post.PostCacheService().GetCachedIsLikedPost(ctx, postID.Hex(), userID, &isLiked)
	if err == nil {
		//fmt.Println("cache hit", isLiked)
		return isLiked, nil
	}

	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"post_id": postID,
			"user_id": userID,
		},
	)
	if err != nil {
		return false, err
	}

	err = post.PostCacheService().CacheIsLikedPost(ctx, postID.Hex(), userID, count > 0)
	if err == nil {
		postItem, err := r.GetPostByID(ctx, postID, userID, key)
		if err == nil {
			err = post.PostCacheService().CachePost(ctx, postID.Hex(), postItem)
		}
	}

	return count > 0, nil
}

func (r *postRepository) GetPostLikes(ctx context.Context, postID primitive.ObjectID) (int64, error) {
	count, err := r.db.Collection(postLikeCollection).CountDocuments(
		ctx,
		bson.M{"post_id": postID},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}
