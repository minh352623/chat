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
	"ecom/pkg/pagination"
	"fmt"
	"strings"
	"sync"

	"go.uber.org/zap"
)

type reelInfoServiceImpl struct {
	reelRepo        repo.IReelRepository
	peerTubeService peertube.IPeerTubeService
}

func NewReelInfoServiceImpl(
	reelRepo repo.IReelRepository,
	peerTubeService peertube.IPeerTubeService,
) reels.IReelInfoService {
	return &reelInfoServiceImpl{
		reelRepo:        reelRepo,
		peerTubeService: peerTubeService,
	}
}

func (reel *reelInfoServiceImpl) GetReelCommentByID(ctx context.Context, reelID string, commentID int, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelComment, error) {
	var cursor *string

	for {
		comments, err := reel.ListCommentsByReelID(ctx, reelID, 50, cursor, apiKey, userInfo)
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

		if !comments.HasNext {
			break
		}

		cursor = &comments.NextCursor
	}

	return nil, fmt.Errorf("comment with ID %d not found", commentID)
}

func (reel *reelInfoServiceImpl) ListCommentsByReelID(ctx context.Context, reelID string, limit int, cursor *string, key string, userInfo model.JwtPayloadKc) (*model.ReelCommentResponse, error) {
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

	userMapping, err := reel.peerTubeService.GetPeerTubeUserMapping(ctx, userInfo.Sub.String(), userInfo)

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

	var (
		peerTubeReplies          []model.PeerTubeComment
		reelCommentNotifications []model.ReelCommentNotification
		commentIds               []int
	)
	mappedAllComments := make(map[int]model.ReelSimpleComment)
	mappedCommentReplies := make(map[int][]model.ReelSimpleComment)

	if ptComments != nil {
		for _, comment := range ptComments.Comments {
			commentInfo := reel.convertPeerTubeCommentToCommentReply(&comment.Comment)
			commentInfo.Commenter = mappedAccountUserInfo[comment.Comment.Account.ID]
			commentInfo.CommenterID = commentInfo.Commenter.ID.String()
			commentInfo.ReelID = reelID
			mappedAllComments[comment.Comment.ID] = commentInfo
			peerTubeReplies = append(peerTubeReplies, comment.Replies...)
			reelComment = append(reelComment, model.ReelComment{
				ReelSimpleComment: commentInfo,
			})
			commentIds = append(commentIds, comment.Comment.ID)
		}
	}
	for _, reply := range peerTubeReplies {
		commentInfo := reel.convertPeerTubeCommentToCommentReply(&reply)
		commentInfo.Commenter = mappedAccountUserInfo[reply.Account.ID]
		commentInfo.CommenterID = commentInfo.Commenter.ID.String()
		commentInfo.ReelID = reelID
		mappedCommentReplies[reply.ThreadID] = append(mappedCommentReplies[reply.ThreadID], commentInfo)
		mappedAllComments[reply.ID] = commentInfo
		commentIds = append(commentIds, reply.ID)
	}

	reelCommentNotifications, err = reel.reelRepo.ListCommentNotificationByCommentIds(ctx, commentIds, userInfo.Sub.String())
	if err != nil {
		return nil, err
	}

	mappedNotification := make(map[int]model.ReelCommentNotification)
	for _, notification := range reelCommentNotifications {
		mappedNotification[notification.NotificationID] = notification
	}

	for i, comment := range reelComment {
		reelComment[i].Replies = append(comment.Replies, mappedCommentReplies[comment.ID]...)
		commentNotification, ok := mappedNotification[comment.ID]
		isRead := true
		if ok {
			isRead = commentNotification.Status == model.NotificationStatusRead
		}
		reelComment[i].IsRead = isRead

		for j, reply := range reelComment[i].Replies {
			if reply.ReplyToCommentID != nil {
				replyTo, _ := mappedAllComments[*reply.ReplyToCommentID]
				if _, ok := mappedAllComments[*reply.ReplyToCommentID]; ok {
					replyToNotification, ok := mappedNotification[replyTo.ID]
					isReadReplyTo := true
					if ok {
						isReadReplyTo = replyToNotification.Status == model.NotificationStatusRead
					}
					replyTo.IsRead = isReadReplyTo
				}
				reelComment[i].Replies[j].ReplyToComment = &replyTo
				replyNotification, ok := mappedNotification[reply.ID]
				isReadReply := true
				if ok {
					isReadReply = replyNotification.Status == model.NotificationStatusRead
				}
				reelComment[i].Replies[j].IsRead = isReadReply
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
		Replies:          int64(ptComment.TotalReplies),
	}
}

func (reel *reelInfoServiceImpl) GetReelByIDForUser(ctx context.Context, reelID string, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error) {
	userMapping, err := reel.peerTubeService.GetOrCreatePeerTubeUser(ctx, userInfo)
	if err != nil {
		return nil, err
	}

	reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, reelID, &userID, apiKey, userMapping)
	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, userInfo model.JwtPayloadKc) (*model.ReelResponse, error) {
	var (
		wg            sync.WaitGroup
		err           error
		reelsResponse *model.ReelResponse
	)

	reelIsLiked := false
	totalUnreadComments := int64(0)
	oldestUnreadCommentID := int64(0)
	totalComments := int64(0)

	wg.Add(4)
	go func() {
		defer wg.Done()
		reelsResponse, err = reel.GetReelByIDForUser(ctx, reelID, userID, apiKey, userInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelID, userID, &reelIsLiked)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		totalComments, err = reel.reelRepo.GetTotalComments(ctx, reelID)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		totalUnreadComments, oldestUnreadCommentID, err = reel.reelRepo.CountUnreadComments(ctx, reelID, &userID, 0)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	reelsResponse.Liked = reelIsLiked
	reelOwner, _ := user.UserService().GetUserByID(ctx, reelsResponse.OwnerID, apiKey)

	if reelOwner != nil {
		reelsResponse.Owner = &model.AuthorBaseInfoDto{
			ID:        reelOwner.ID,
			Email:     reelOwner.Email,
			FirstName: reelOwner.FirstName,
			LastName:  reelOwner.LastName,
			Avatar:    reelOwner.Avatar,
		}
	}

	reelsResponse.Liked = reelIsLiked
	reelsResponse.TotalUnreadComments = totalUnreadComments
	reelsResponse.OldestUnreadComment = &oldestUnreadCommentID
	reelsResponse.TotalComments = int(totalComments)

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
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey, userMapping)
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
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey, userMapping)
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
			reelResponse, err := reel.reelRepo.GetReelResponseFromPeerTube(ctx, video.UUID, &userID, apiKey, userMapping)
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
