package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"ecom/pkg/pagination"
	"fmt"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type reelInfoServiceImpl struct {
	reelRepo    repo.IReelRepository
	commentRepo repo.ICommentRepository
}

func NewReelInfoServiceImpl(
	reelRepo repo.IReelRepository,
	commentRepo repo.ICommentRepository,
) reels.IReelInfoService {
	return &reelInfoServiceImpl{
		reelRepo:    reelRepo,
		commentRepo: commentRepo,
	}
}

func (reel *reelInfoServiceImpl) GetReelByIDForUser(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error) {
	baseVisibility := bson.M{"$and": []bson.M{
		{
			"type":   model.PostReelType,
			"status": bson.M{"$ne": model.ReelStatusDeleted},
		},
		bson.M{"$or": []bson.M{
			{"owner_id": userID},
			bson.M{"$and": []bson.M{
				bson.M{"owner_id": bson.M{"$ne": userID}},
				bson.M{"notification_status": bson.M{"$eq": model.NotificationSendStatusSent}},
				bson.M{"status": bson.M{"$in": []model.ReelStatus{model.ReelStatusPublished}}},
				bson.M{"approving_status": bson.M{"$in": []model.ReelApprovingStatus{model.ReelApprovingStatusApproved}}},
			}},
		}},
	}}

	reelResponse, err := reel.GetReelByID(ctx, reelID, userID, apiKey, baseVisibility)

	if err != nil {
		return nil, err
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByIDForAdmin(ctx context.Context, reelID string, userID string, apiKey string) (*model.ReelResponse, error) {
	baseVisibility := bson.M{"$and": []bson.M{
		{
			"type":   model.PostReelType,
			"status": bson.M{"$ne": model.ReelStatusDeleted},
		},
	}}

	reelResponse, err := reel.GetReelByID(ctx, reelID, userID, apiKey, baseVisibility)

	if err != nil {
		return &model.ReelResponse{}, nil
	}

	return reelResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelByID(ctx context.Context, reelID string, userID string, apiKey string, baseVisibility bson.M) (*model.ReelResponse, error) {
	var (
		wg            sync.WaitGroup
		err           error
		reelsResponse model.ReelResponse
		reelsBaseInfo model.ReelBaseInfo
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
		parsedID, _ := bson.ObjectIDFromHex(reelID)
		reelsBaseInfo, err = reel.reelRepo.FindOneByID(ctx, parsedID, &baseVisibility)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	if reelsBaseInfo.ID.IsZero() {
		return nil, fmt.Errorf("reel not found")
	}

	reelOwner, err := user.UserService().GetUserByID(ctx, reelsBaseInfo.OwnerID, apiKey)

	reelsResponse = model.ReelResponse{
		ReelBaseInfo: reelsBaseInfo,
	}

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
	oldestUnreadCommentID := ""

	wg.Add(3)
	go func() {
		defer wg.Done()
		totalUnreadComments, oldestUnreadCommentID, _ = reel.commentRepo.CountUnreadComments(ctx, reelsResponse.ID.Hex(), userInfo.ID.String(), userInfo.ID.String())
	}()
	go func() {
		defer wg.Done()
		err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelsResponse.ID.Hex(), userID, &liked)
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

	return &reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForUser(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams) (*model.ReelCursorResponse, error) {
	baseVisibility := bson.M{"$and": []bson.M{
		{
			"type":   model.PostReelType,
			"status": bson.M{"$ne": model.ReelStatusDeleted},
		},
		bson.M{"$or": []bson.M{
			{"owner_id": userID},
			bson.M{"$and": []bson.M{
				bson.M{"owner_id": bson.M{"$ne": userID}},
				bson.M{"notification_status": bson.M{"$eq": model.NotificationSendStatusSent}},
				bson.M{"status": bson.M{"$in": []model.ReelStatus{model.ReelStatusPublished}}},
				bson.M{"approving_status": bson.M{"$in": []model.ReelApprovingStatus{model.ReelApprovingStatusApproved}}},
			}},
		}},
	}}

	reelsResponse, err := reel.GetReelsWithCursor(ctx, userID, apiKey, cursorParams, baseVisibility)

	if err != nil {
		return &model.ReelCursorResponse{}, nil
	}

	return reelsResponse, nil
}

func (reel *reelInfoServiceImpl) GetReelsWithCursorForAdmin(ctx context.Context, userID string, apiKey string, cursorParams model.ReelCursorParams) (*model.ReelCursorResponse, error) {
	baseVisibility := bson.M{"$and": []bson.M{
		{
			"type":   model.PostReelType,
			"status": bson.M{"$ne": model.ReelStatusDeleted},
		},
		//bson.M{"$or": []bson.M{
		//	bson.M{"$and": []bson.M{
		//		//bson.M{"owner_id": bson.M{"$ne": userID}},
		//		//bson.M{"notification_status": bson.M{"$eq": model.NotificationSendStatusSent}},
		//		//bson.M{"status": bson.M{"$in": []model.ReelStatus{model.ReelStatusPublished}}},
		//		//bson.M{"approving_status": bson.M{"$in": []model.ReelApprovingStatus{model.ReelApprovingStatusApproved}}},
		//	}},
		//}},
	}}

	reelsResponse, err := reel.GetReelsWithCursor(ctx, userID, apiKey, cursorParams, baseVisibility)

	if err != nil {
		return &model.ReelCursorResponse{}, nil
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
		oldestUnreadCommentID := ""

		wg.Add(3)
		go func() {
			defer wg.Done()
			totalUnreadComments, oldestUnreadCommentID, _ = reel.commentRepo.CountUnreadComments(ctx, reelItem.ID.Hex(), userInfo.ID.String(), userInfo.ID.String())
		}()
		go func() {
			defer wg.Done()
			err = reels.ReelCacheService().GetCachedIsLiked(ctx, reelItem.ID.Hex(), userID, &liked)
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
		reelsResponse = append(reelsResponse, item)
	}

	hasNext := len(reelsResponse) > *cursorParams.Limit
	if hasNext {
		reelsResponse = reelsResponse[:*cursorParams.Limit]
	}

	var nextCursor string
	if hasNext && len(reelsResponse) > 0 {
		lastReel := reelsResponse[len(reelsResponse)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastReel.ID,
			CreatedAt: lastReel.UpdatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	return &model.ReelCursorResponse{
		Reels:      reelsResponse,
		Total:      int(totalRecords),
		HasMore:    nextCursor != "",
		NextCursor: nextCursor,
	}, nil
}
