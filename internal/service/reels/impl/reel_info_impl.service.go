package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/peertube"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"ecom/pkg/pagination"
	"fmt"
	"strings"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

type reelInfoServiceImpl struct {
	reelRepo        repo.IReelRepository
	commentRepo     repo.ICommentRepository
	peerTubeService peertube.IPeerTubeService
}

func NewReelInfoServiceImpl(
	reelRepo repo.IReelRepository,
	commentRepo repo.ICommentRepository,
	peerTubeService peertube.IPeerTubeService,
) reels.IReelInfoService {
	return &reelInfoServiceImpl{
		reelRepo:        reelRepo,
		commentRepo:     commentRepo,
		peerTubeService: peerTubeService,
	}
}

func (reel *reelInfoServiceImpl) GetReelCommentByID(ctx context.Context, reelID string, commentID int, userID string, apiKey string) (*model.ReelComment, error) {
	comments, err := reel.ListCommentsByPostID(ctx, reelID, 1000, nil, userID, apiKey)
	if err != nil {
		return nil, err
	}

	for _, comment := range comments.Comments {
		if comment.ID == commentID {
			return &comment, nil
		}
		for _, reply := range comment.Replies {
			if reply.ID == commentID {
				return &model.ReelComment{
					ReelSimpleComment: reply,
					Replies:           []model.ReelSimpleComment{},
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("comment not found")
}

func (reel *reelInfoServiceImpl) ListCommentsByPostID(ctx context.Context, reelID string, limit int, cursor *string, userID string, key string) (*model.ReelCommentResponse, error) {
	var (
		err          error
		count        = 10
		start        = 0
		usersMapping []model.PeerTubeUserMapping
		reelComment  []model.ReelComment
	)

	if limit != 0 {
		count = limit
	}

	if cursor != nil && *cursor != "" {
		cursorAct, err := pagination.DecodeReelsCursor(*cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		start = cursorAct.Start
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID)

	if err != nil {
		return nil, err
	}

	token, err := httpclient.NewPeerTubeClient().GetUserToken(ctx, userMapping.PeerTubeUsername, userMapping.PeerTubePassword)
	if err != nil {
		return nil, err
	}

	ptComments, err := httpclient.NewPeerTubeClient().GetFlattenedComments(ctx, reelID, token.AccessToken, start, count)

	if ptComments != nil {
		usersMapping, err = reel.peerTubeService.FindUsersMapping(ctx, ptComments.AccountIds)
		if err != nil {
			return nil, err
		}
	}

	mappedUserIDAccountID := make(map[string]int)

	for _, userMapping := range usersMapping {
		mappedUserIDAccountID[userMapping.UserID] = userMapping.AccountID
	}

	userIDs := make([]string, 0, len(usersMapping))
	for _, userMapping := range usersMapping {
		userIDs = append(userIDs, userMapping.UserID)
	}

	users, err := user.UserService().ListUserByIds(ctx, userIDs, key)

	if err != nil {
		return nil, err
	}

	mappedAccountUserInfo := make(map[int]model.AuthorBaseInfoDto)
	for _, userInfo := range *users {
		mappedAccountUserInfo[mappedUserIDAccountID[userInfo.ID.String()]] = model.AuthorBaseInfoDto{
			ID:        userInfo.ID,
			Email:     userInfo.Email,
			FirstName: userInfo.FirstName,
			LastName:  userInfo.LastName,
			Avatar:    userInfo.Avatar,
		}
	}

	var peerTubeReplies []model.PeerTubeComment
	mappedAllComments := make(map[int]model.ReelSimpleComment)
	mappedCommentReplies := make(map[int][]model.ReelSimpleComment)

	if ptComments != nil {
		for _, comment := range ptComments.Comments {
			commentInfo := reel.convertPeerTubeCommentToCommentReply(&comment.Comment)
			commentInfo.Commenter = mappedAccountUserInfo[comment.Comment.Account.ID]
			mappedAllComments[comment.Comment.ID] = commentInfo
			peerTubeReplies = append(peerTubeReplies, comment.Replies...)
			reelComment = append(reelComment, model.ReelComment{
				ReelSimpleComment: commentInfo,
			})
		}
	}
	for _, reply := range peerTubeReplies {
		commentInfo := reel.convertPeerTubeCommentToCommentReply(&reply)
		commentInfo.Commenter = mappedAccountUserInfo[reply.Account.ID]
		mappedCommentReplies[reply.ThreadID] = append(mappedCommentReplies[reply.ThreadID], commentInfo)
		mappedAllComments[reply.ID] = commentInfo
	}
	for i, comment := range reelComment {
		reelComment[i].Replies = append(comment.Replies, mappedCommentReplies[comment.ID]...)
		for j, reply := range reelComment[i].Replies {
			if reply.ReplyToCommentID != nil {
				replyTo, _ := mappedAllComments[*reply.ReplyToCommentID]
				reelComment[i].Replies[j].ReplyToComment = &replyTo
			}
		}
	}

	reelsResponse := model.ReelCommentResponse{
		Comments:     reelComment,
		HasNext:      false,
		NextCursor:   "",
		TotalComment: 0,
		TotalCount:   0,
	}

	if ptComments != nil {
		reelsResponse.TotalComment = ptComments.Total
		reelsResponse.TotalCount = len(ptComments.Comments)
		if len(ptComments.Comments) > 0 {
			lastItem := ptComments.Comments[len(ptComments.Comments)-1]

			if ptComments.Total-start > len(ptComments.Comments) {
				reelsResponse.HasNext = true
				reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
					pagination.CursorInfoForReels{
						ID:    string(lastItem.Comment.ID),
						Start: start + count,
					},
				)
			}
		}
	}

	return &reelsResponse, nil
}

func (reel *reelInfoServiceImpl) convertPeerTubeCommentToCommentReply(ptComment *model.PeerTubeComment) model.ReelSimpleComment {
	return model.ReelSimpleComment{
		ID:               ptComment.ID,
		Content:          ptComment.Text,
		ReplyToCommentID: &ptComment.InReplyToID,
		CreatedAt:        ptComment.CreatedAt,
		UpdatedAt:        ptComment.UpdatedAt,
	}
}

func (reel *reelInfoServiceImpl) GetReelByIDForUser(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error) {
	reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, reelID, &userID, apiKey)

	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByIDForAdmin(ctx context.Context, reelID string, apiKey string, userID string) (*model.ReelResponse, error) {
	reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, reelID, &userID, apiKey)

	if err != nil {
		return &model.ReelResponse{}, nil
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, baseVisibility bson.M) (*model.ReelResponse, error) {
	var (
		wg            sync.WaitGroup
		err           error
		reelsResponse *model.ReelResponse
		userInfo      *vo.UserDto
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, apiKey)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		reelsResponse, err = reel.GetReelByIDForUser(ctx, reelID, userID, apiKey)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	fmt.Println(userInfo.ID)

	reelOwner, err := user.UserService().GetUserByID(ctx, reelsResponse.OwnerID, apiKey)

	if reelOwner != nil {
		reelsResponse.Owner = &model.AuthorBaseInfoDto{
			ID:        reelOwner.ID,
			Email:     reelOwner.Email,
			FirstName: reelOwner.FirstName,
			LastName:  reelOwner.LastName,
			Avatar:    reelOwner.Avatar,
		}
	}

	liked := false

	totalUnreadComments := int64(0)
	oldestUnreadCommentID := int64(0)

	wg.Add(3)
	go func() {
		defer wg.Done()
		totalUnreadComments, oldestUnreadCommentID, _ = reel.reelRepo.CountUnreadComments(ctx, reelsResponse.ID, &userID, 0)
	}()
	go func() {
		defer wg.Done()
		err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelsResponse.ID, userID, &liked)
		if err != nil {
			return
		}
		reelsResponse.Liked = liked
	}()
	go func() {
		defer wg.Done()
		totalComments, err := reel.reelRepo.GetTotalComments(ctx, reelsResponse.ID)
		if err != nil {
			return
		}
		reelsResponse.TotalComments = int(totalComments)
	}()
	wg.Wait()

	reelsResponse.Liked = liked
	reelsResponse.TotalUnreadComments = totalUnreadComments
	reelsResponse.OldestUnreadComment = &oldestUnreadCommentID

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetMyReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error) {
	var wg sync.WaitGroup
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasMore: false,
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		return nil, err
	}

	params := model.PeerTubeListVideosParams{
		Sort:  "-best",
		Count: 10,
	}

	if cursorParams.Limit != nil {
		params.Count = *cursorParams.Limit
	}

	if cursorParams.Cursor != nil && *cursorParams.Cursor != "" {
		params.Start = 0
		cursorAct, err := pagination.DecodeReelsCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		params.Start = cursorAct.Start
	}

	userMail := userMapping.PeerTubeUsername
	username := strings.Split(userMail, "@")[0]
	params.Username = &username

	listVideos, err := reel.peerTubeService.ListVideos(ctx, userMapping, params)
	if err != nil {
		return nil, err
	}

	wg.Add(len(listVideos.Data))
	for _, video := range listVideos.Data {
		go func() {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey)
			if err != nil {
				return
			}
			reelsResponse.Reels = append(reelsResponse.Reels, *reelResponse)
		}()
	}
	wg.Wait()

	reelsResponse.Total = listVideos.Total

	if len(reelsResponse.Reels) > 0 {
		lastItem := reelsResponse.Reels[len(reelsResponse.Reels)-1]

		if reelsResponse.Total-params.Start > len(reelsResponse.Reels) {
			reelsResponse.HasMore = true
			reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
				pagination.CursorInfoForReels{
					ID:    lastItem.ID,
					Start: params.Start + params.Count,
				},
			)
		}
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForUser(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, userInfo model.JwtPayloadKc) (*model.ReelCursorResponse, error) {
	var wg sync.WaitGroup
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasMore: false,
	}

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID, userInfo)
	if err != nil {
		global.Logger.Error("failed to get user mapping", zap.Error(err))
		return reelsResponse, nil
	}

	params := model.PeerTubeListVideosParams{
		Sort:  "-best",
		Count: 10,
	}

	if cursorParams.Limit != nil {
		params.Count = *cursorParams.Limit
	}

	if cursorParams.Cursor != nil && *cursorParams.Cursor != "" {
		params.Start = 0
		cursorAct, err := pagination.DecodeReelsCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		params.Start = cursorAct.Start
	}

	listVideos, err := reel.peerTubeService.ListVideos(ctx, userMapping, params)
	if err != nil {
		return nil, err
	}

	wg.Add(len(listVideos.Data))
	for _, video := range listVideos.Data {
		go func() {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey)
			if err != nil {
				return
			}
			reelsResponse.Reels = append(reelsResponse.Reels, *reelResponse)
		}()
	}
	wg.Wait()

	reelsResponse.Total = listVideos.Total

	if len(reelsResponse.Reels) > 0 {
		lastItem := reelsResponse.Reels[len(reelsResponse.Reels)-1]

		if reelsResponse.Total-params.Start > len(reelsResponse.Reels) {
			reelsResponse.HasMore = true
			reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
				pagination.CursorInfoForReels{
					ID:    lastItem.ID,
					Start: params.Start + params.Count,
				},
			)
		}
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams) (*model.ReelCursorResponse, error) {
	var wg sync.WaitGroup
	reelsResponse := &model.ReelCursorResponse{
		Reels:   make([]model.ReelResponse, 0),
		HasMore: false,
	}

	params := model.PeerTubeListVideosParams{
		Sort:  "-createdAt",
		Count: 10,
	}

	if cursorParams.Limit != nil {
		params.Count = *cursorParams.Limit
	}

	if cursorParams.Cursor != nil && *cursorParams.Cursor != "" {
		params.Start = 0
		cursorAct, err := pagination.DecodeReelsCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		params.Start = cursorAct.Start
	}

	if cursorParams.Privacy != nil {
		params.Privacy = cursorParams.Privacy
	}

	filterPrivacy := int(model.PeerTubePrivacyPublic)

	switch cursorParams.ApprovingStatus {
	case model.ReelApprovingStatusPending:
		filterPrivacy = int(model.PeerTubePrivacyPrivate)
	case model.ReelApprovingStatusRejected:
		filterPrivacy = int(model.PeerTubePrivacyUnlisted)
	default:
		filterPrivacy = int(model.PeerTubePrivacyPublic)
	}

	params.Privacy = &filterPrivacy

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userID)

	if err != nil {
		return nil, err
	}

	listVideos, err := reel.peerTubeService.ListVideos(ctx, userMapping, params)
	if err != nil {
		return nil, err
	}

	wg.Add(len(listVideos.Data))
	for _, video := range listVideos.Data {
		go func() {
			defer wg.Done()
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey)
			if err != nil {
				return
			}
			reelsResponse.Reels = append(reelsResponse.Reels, *reelResponse)
		}()
	}
	wg.Wait()

	reelsResponse.Total = listVideos.Total

	if len(reelsResponse.Reels) > 0 {
		lastItem := reelsResponse.Reels[len(reelsResponse.Reels)-1]

		if reelsResponse.Total-params.Start > len(reelsResponse.Reels) {
			reelsResponse.HasMore = true
			reelsResponse.NextCursor, _ = pagination.EncodeCursorForReels(
				pagination.CursorInfoForReels{
					ID:    lastItem.ID,
					Start: params.Start + params.Count,
				},
			)
		}
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursor(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams, baseVisibility bson.M) (*model.ReelCursorResponse, error) {
	var (
		wg            sync.WaitGroup
		err           error
		reelsResponse []model.ReelResponse
		reelsBaseInfo []model.ReelBaseInfo
		totalRecords  int64
		userInfo      *vo.UserDto
		detailVideo   *model.VideoDetailsResponse
	)

	if cursorParams.Limit == nil {
		defaultLimit := repo.DefaultLimit
		cursorParams.Limit = &defaultLimit
	}
	if cursorParams.Sort == nil {
		defaultSort := repo.DefaultSort
		cursorParams.Sort = &defaultSort
	}
	if cursorParams.Sorted == nil {
		defaultSorted := repo.DefaultSorted
		cursorParams.Sorted = &defaultSorted
	}

	opts := options.Find().SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).SetLimit(int64(*cursorParams.Limit + 1))

	var reelFilter bson.M

	if cursorParams.Cursor != nil {
		cursorAct, err := pagination.DecodeActivitiesCursor(*cursorParams.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}

		if oid, convErr := bson.ObjectIDFromHex(cursorAct.ID); convErr == nil {
			reelFilter = pagination.BuildCursorFilter(&pagination.CursorInfo{ID: oid, CreatedAt: cursorAct.CreatedAt}, baseVisibility)
		} else {
			reelFilter = bson.M{}
			for k, v := range baseVisibility {
				reelFilter[k] = v
			}
			reelFilter["$or"] = []bson.M{
				{"updated_at": bson.M{"$lt": cursorAct.CreatedAt}},
			}
		}
	} else {
		reelFilter = baseVisibility
	}

	wg.Add(3)
	go func() {
		defer wg.Done()
		userInfo, err = user.UserService().GetUserByID(ctx, userID, apiKey)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		reelsBaseInfo, err = reel.reelRepo.FindManyWithCursor(ctx, reelFilter, opts)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		totalRecords, err = reel.reelRepo.CountWithFilter(ctx, baseVisibility)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return &model.ReelCursorResponse{}, err
	}

	fmt.Println(userInfo.ID.String())

	if len(reelsBaseInfo) == 0 {
		return &model.ReelCursorResponse{
			Reels: make([]model.ReelResponse, 0),
		}, nil
	}

	userIds := make([]string, len(reelsBaseInfo))

	for _, reelItem := range reelsBaseInfo {
		userIds = append(userIds, reelItem.OwnerID)
	}

	wg.Add(len(userIds))
	mappedOwners := make(map[string]*model.AuthorBaseInfoDto, len(userIds))
	for _, userId := range userIds {
		go func() {
			defer wg.Done()
			reelOwner, err := user.UserService().GetUserByID(ctx, userId, apiKey)
			if err == nil {
				mappedOwners[userId] = &model.AuthorBaseInfoDto{
					ID:        reelOwner.ID,
					Email:     reelOwner.Email,
					FirstName: reelOwner.FirstName,
					LastName:  reelOwner.LastName,
					Avatar:    reelOwner.Avatar,
				}
			}
		}()
	}
	wg.Wait()

	for _, reelItem := range reelsBaseInfo {
		var (
			totalComments int64
		)

		item := model.ReelResponse{
			ReelBaseInfo: reelItem,
		}

		if _, ok := mappedOwners[reelItem.OwnerID]; ok {
			item.Owner = &model.AuthorBaseInfoDto{
				ID:        mappedOwners[reelItem.OwnerID].ID,
				Email:     mappedOwners[reelItem.OwnerID].Email,
				FirstName: mappedOwners[reelItem.OwnerID].FirstName,
				LastName:  mappedOwners[reelItem.OwnerID].LastName,
				Avatar:    mappedOwners[reelItem.OwnerID].Avatar,
			}
		}

		liked := false

		totalUnreadComments := int64(0)
		oldestUnreadCommentID := int64(0)

		wg.Add(3)
		go func() {
			defer wg.Done()
			totalUnreadComments, oldestUnreadCommentID, _ = reel.reelRepo.CountUnreadComments(ctx, reelItem.ID, &userID, 0)
		}()
		go func() {
			defer wg.Done()
			err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelItem.ID, userID, &liked)
			if err != nil {
				return
			}
			item.Liked = liked
		}()
		go func() {
			defer wg.Done()
			totalComments, err = reel.reelRepo.GetTotalComments(ctx, reelItem.ID)
			if err != nil {
				return
			}
		}()
		wg.Wait()

		item.TotalComments = int(totalComments)
		item.Liked = liked
		item.TotalUnreadComments = totalUnreadComments
		item.OldestUnreadComment = &oldestUnreadCommentID

		if detailVideo != nil {
			itemMedia := make([]model.Media, 1)
			item.Media = append(itemMedia, model.Media{
				Type: "video",
				URL:  detailVideo.PlaylistURL,
			})
		}
		reelsResponse = append(reelsResponse, item)
	}

	hasNext := len(reelsResponse) > *cursorParams.Limit
	if hasNext {
		reelsResponse = reelsResponse[:*cursorParams.Limit]
	}

	var nextCursor string
	//if hasNext && len(reelsResponse) > 0 {
	//	lastReel := reelsResponse[len(reelsResponse)-1]
	//	cursorInfo := pagination.CursorInfo{
	//		ID:        lastReel.ID,
	//		CreatedAt: lastReel.UpdatedAt,
	//	}
	//	nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	//}

	return &model.ReelCursorResponse{
		Reels:      reelsResponse,
		Total:      int(totalRecords),
		HasMore:    nextCursor != "",
		NextCursor: nextCursor,
	}, nil
}
