package repo

import (
	"context"
	"ecom/internal/model"
	chat2 "ecom/internal/service/chat"
	_ "ecom/internal/service/notification"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"ecom/pkg/pagination"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IActivityRepository interface {
	ListActivities(ctx context.Context, cursor string, limit int, userID string, apiKey string, email string) (*vo.ActivitiesResponse, error)
	GetActivityById(ctx context.Context, id string, userID string, apiKey string) (*vo.ActivityItem, error)
}

type activityRepository struct {
	db       *mongo.Database
	postRepo IPostRepository
}

func NewActivityRepository(db *mongo.Database, postRepo IPostRepository) IActivityRepository {
	return &activityRepository{db: db, postRepo: postRepo}
}

const (
	activityPostCollection     = "posts"
	activityChatRoomCollection = "chat_rooms"
)

func (r *activityRepository) ListActivities(ctx context.Context, cursor string, limit int, userID string, apiKey string, email string) (*vo.ActivitiesResponse, error) {
	var (
		allMembers        *[]vo.RoleDto
		wg                sync.WaitGroup
		postDocs          []model.Post
		chatDocs          []vo.ChatRoomResponse
		err               error
		mappedChatMembers = make(map[string]*vo.RoleDto)
		mappedPostOwners  = make(map[string]*vo.UserDto)
		rawDocs           []model.ChatRoom
		roomChatData      []vo.GetRoomsChatByUserRes
		totalComments     int64
	)

	limit = pagination.GetDefaultLimit(limit, 20, 50)

	cursorAct, err := pagination.DecodeActivitiesCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}

	baseVisibility := bson.M{"$or": []bson.M{
		{"owner_id": userID},
		bson.M{"$and": []bson.M{
			bson.M{"owner_id": bson.M{"$ne": userID}},
			bson.M{"participants": bson.M{"$in": []string{userID}}},
			bson.M{"notification_status": bson.M{"$ne": model.NotificationSendStatusSent}},
			bson.M{"status": bson.M{"$in": []model.PostStatus{model.PostStatusPublished}}},
		}},
		bson.M{"$and": []bson.M{
			bson.M{"owner_id": bson.M{"$ne": userID}},
			bson.M{"participants": bson.M{"$in": []string{userID}}},
			bson.M{"notification_status": bson.M{"$eq": model.NotificationSendStatusSent}},
		}},
		bson.M{"$and": []bson.M{
			bson.M{"owner_id": userID},
			bson.M{"notification_status": bson.M{"$ne": model.NotificationSendStatusUnsent}},
		}},
	}}

	var postFilter bson.M
	if cursorAct != nil {
		if oid, convErr := bson.ObjectIDFromHex(cursorAct.ID); convErr == nil {
			postFilter = pagination.BuildCursorFilter(&pagination.CursorInfo{ID: oid, CreatedAt: cursorAct.CreatedAt}, baseVisibility)
		} else {
			postFilter = bson.M{}
			for k, v := range baseVisibility {
				postFilter[k] = v
			}
			postFilter["$or"] = []bson.M{
				{"updated_at": bson.M{"$lt": cursorAct.CreatedAt}},
			}
		}
	} else {
		postFilter = baseVisibility
	}

	chatFilter := pagination.BuildCursorFilterStringID(cursorAct, bson.M{"participants": bson.M{"$in": []string{userID}}})

	opts := options.Find().SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).SetLimit(int64(limit + 1))

	wg.Add(4)
	go func() {
		defer wg.Done()
		allMembers, err = user.UserService().GetAllRolesIsContact(ctx, apiKey, email)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		postFilter = bson.M{"$and": append([]bson.M{}, postFilter, bson.M{"status": bson.M{"$ne": model.PostStatusDeleted}, "type": bson.M{"$ne": model.PostReelType}})}
		postCur, err := r.db.Collection(activityPostCollection).Find(ctx, postFilter, opts)
		if err != nil {
			return
		}
		defer postCur.Close(ctx)
		if err := postCur.All(ctx, &postDocs); err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		chatCur, err := r.db.Collection(activityChatRoomCollection).Find(ctx, chatFilter, opts)
		if err != nil {
			return
		}
		defer chatCur.Close(ctx)
		if err := chatCur.All(ctx, &rawDocs); err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		roomChatData, _ = chat2.ChatInfo().GetRoomsChatByUser(ctx, vo.GetRoomsChatByUserReq{
			UserID:     userID,
			OnlyUnread: true,
		})
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	if allMembers != nil {
		for _, member := range *allMembers {
			if _, ok := mappedChatMembers[member.ID.String()]; ok {
				continue
			}
			if member.ID != uuid.Nil {
				mappedChatMembers[member.Slug] = &member
			}
		}
	}

	if len(rawDocs) > 0 {
		mappedRoomChat := make(map[string]vo.GetRoomsChatByUserRes)
		for _, roomChat := range roomChatData {
			mappedRoomChat[roomChat.ID] = roomChat
		}
		for _, raw := range rawDocs {
			if _, ok := mappedRoomChat[raw.ID]; ok {
				chatDoc := vo.ChatRoomResponse{
					ID:              mappedRoomChat[raw.ID].ID,
					Name:            mappedRoomChat[raw.ID].Name,
					Logo:            mappedRoomChat[raw.ID].Logo,
					Participants:    mappedRoomChat[raw.ID].Participants,
					CreatedAt:       mappedRoomChat[raw.ID].CreatedAt,
					UpdatedAt:       mappedRoomChat[raw.ID].UpdatedAt,
					MessageNewCount: mappedRoomChat[raw.ID].MessageNewCount,
					LastMessage:     mappedRoomChat[raw.ID].LastMessage,
				}
				if mappedRoomChat[raw.ID].LastMessage != nil {
					chatDoc.Description = mappedRoomChat[raw.ID].LastMessage.Content
				}
				chatDocs = append(chatDocs, chatDoc)
			}
		}
	}

	items := make([]vo.ActivityItem, 0, len(postDocs)+len(chatDocs))
	pi, ci := 0, 0
	for pi < len(postDocs) || ci < len(chatDocs) {
		pickPost := false
		if ci >= len(chatDocs) {
			pickPost = true
		} else if pi < len(postDocs) {
			p := postDocs[pi]
			c := chatDocs[ci]
			pID := p.ID.Hex()
			cID := c.ID
			if p.UpdatedAt.After(c.UpdatedAt) || (p.UpdatedAt.Equal(c.UpdatedAt) && pID > cID) {
				pickPost = true
			}
		}

		if pickPost && pi < len(postDocs) {
			p := postDocs[pi]
			p.Description = p.Content
			var (
				userNotification model.UserNotification
				notification     model.Notification
				owner            *vo.UserDto
			)

			item := vo.ActivityItem{
				Owner:          &model.AuthorBaseInfoDto{},
				Category:       vo.ActivityTypePost,
				ID:             p.ID.Hex(),
				UpdatedAt:      p.UpdatedAt,
				Content:        p.Content,
				Description:    p.Content,
				Title:          p.Title,
				Type:           p.Type,
				Info:           p.Info,
				Value:          p.Value,
				OwnerID:        p.OwnerID,
				Media:          p.Media,
				Sound:          p.Sound,
				Likes:          p.Likes,
				Tags:           p.Tags,
				Status:         p.Status,
				NotificationID: "",
				//Participants:   p.Participants,
				IsAllowComment: p.IsAllowComment,
				CreatedAt:      p.CreatedAt,
			}

			liked := false
			itemID, _ := bson.ObjectIDFromHex(item.ID)

			wg.Add(4)
			go func() {
				defer wg.Done()
				if _, ok := mappedPostOwners[item.OwnerID]; ok {
					owner = mappedPostOwners[item.OwnerID]
				} else {
					owner, err = user.UserService().GetUserByID(ctx, item.OwnerID, apiKey)
					if err == nil {
						mappedPostOwners[item.OwnerID] = owner
					}
				}

				if owner != nil {
					item.Owner = &model.AuthorBaseInfoDto{
						ID:        owner.ID,
						Email:     owner.Email,
						FirstName: owner.FirstName,
						LastName:  owner.LastName,
						Avatar:    owner.Avatar,
					}
				}
			}()
			go func() {
				defer wg.Done()
				err = post.PostCacheService().GetCachedIsLikedPost(ctx, item.ID, userID, &liked)
				if err != nil {
					return
				}
			}()
			go func() {
				defer wg.Done()
				_ = r.db.Collection("notifications").FindOne(ctx, bson.M{"post_id": p.ID}).Decode(&notification)
			}()
			go func() {
				defer wg.Done()
				totalComments, _ = r.postRepo.GetPostTotalComments(ctx, itemID)
			}()
			wg.Wait()

			_ = r.db.Collection("user_notifications").FindOne(ctx, bson.M{"notification_id": notification.ID, "user_id": userID}).Decode(&userNotification)

			fmt.Println(userNotification)

			if !userNotification.NotificationID.IsZero() {
				item.IsRead = userNotification.Status == model.NotificationStatusRead
				item.NotificationID = userNotification.NotificationID.Hex()
			}

			item.TotalComments = int(totalComments)
			item.Liked = liked
			items = append(items, item)
			pi++
		} else if ci < len(chatDocs) {
			c := chatDocs[ci]
			media := make([]model.Media, 0)
			media = append(media, model.Media{
				Type: "image",
				URL:  c.Logo,
			})
			members := make([]*vo.RoleDto, 0)
			for _, member := range c.Participants {
				if _, ok := mappedChatMembers[member]; ok {
					members = append(members, mappedChatMembers[member])
				}
			}
			items = append(items, vo.ActivityItem{
				Category:        vo.ActivityTypeChat,
				ID:              c.ID,
				UpdatedAt:       c.UpdatedAt,
				Name:            c.Name,
				Media:           media,
				Participants:    c.Participants,
				CreatedAt:       c.CreatedAt,
				MessageNewCount: c.MessageNewCount,
				LastMessage:     c.LastMessage,
				Description:     c.Description,
				Members:         members,
			})
			ci++
		}

		if len(items) > limit+5 {
			break
		}
	}

	hasNext := len(items) > limit
	if hasNext {
		items = items[:limit]
	}

	var nextCursor string
	if hasNext && len(items) > 0 {
		last := items[len(items)-1]
		next, _ := pagination.EncodeCursorForActivities(pagination.CursorInfoForActivities{ID: last.ID, CreatedAt: last.UpdatedAt})
		nextCursor = next
	}

	return &vo.ActivitiesResponse{Items: items, HasNext: hasNext, NextCursor: nextCursor}, nil
}

func (r *activityRepository) GetActivityById(ctx context.Context, id string, userID string, apiKey string) (*vo.ActivityItem, error) {
	// Try fetch as post first
	postID, err := bson.ObjectIDFromHex(id)
	media := make([]model.Media, 0)
	if err != nil {
		// If not a post, try chat room by string id
		var chat model.ChatRoom
		err = r.db.Collection(activityChatRoomCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&chat)
		if err == nil {
			// Enrich chat room with user-specific data
			roomChatData, _ := chat2.ChatInfo().GetRoomsChatByUser(ctx, vo.GetRoomsChatByUserReq{UserID: userID, OnlyUnread: false})
			mapped := make(map[string]vo.GetRoomsChatByUserRes)
			for _, rc := range roomChatData {
				mapped[rc.ID] = rc
			}

			media = append(media, model.Media{
				Type: "image",
				URL:  chat.Logo,
			})

			members := make([]*vo.RoleDto, 0)
			for _, member := range chat.Participants {
				exists, err := user.UserService().GetRoleBySlug(ctx, member, apiKey)
				if err == nil {
					members = append(members, exists)
				}
			}

			resp := &vo.ActivityItem{
				Category:     vo.ActivityTypeChat,
				ID:           chat.ID,
				UpdatedAt:    chat.UpdatedAt,
				CreatedAt:    chat.CreatedAt,
				Name:         chat.Name,
				Participants: chat.Participants,
				Media:        media,
				Members:      members,
			}
			if rc, ok := mapped[chat.ID]; ok {
				resp.MessageNewCount = rc.MessageNewCount
				resp.LastMessage = rc.LastMessage
				if rc.LastMessage != nil {
					resp.Description = rc.LastMessage.Content
				}
				if rc.Logo != "" {
					resp.Media = []model.Media{{Type: "image", URL: rc.Logo}}
				}
			}

			return resp, nil
		}
	}
	p, err := r.postRepo.GetPostByID(ctx, postID, userID, apiKey)
	if err == nil && p != nil && p.ID != "" {
		if p.Media != nil {
			media = p.Media
		}

		var userNotification model.UserNotification
		var notification model.Notification
		_ = r.db.Collection("notifications").FindOne(ctx, bson.M{"post_id": p.ID}).Decode(&notification)
		_ = r.db.Collection("user_notifications").FindOne(ctx, bson.M{"notification_id": notification.ID, "user_id": userID}).Decode(&userNotification)

		item := &vo.ActivityItem{
			Category:       vo.ActivityTypePost,
			ID:             p.ID,
			UpdatedAt:      p.UpdatedAt,
			CreatedAt:      p.CreatedAt,
			Content:        p.Content,
			Description:    p.Description,
			Title:          p.Title,
			Type:           p.Type,
			Info:           p.Info,
			Value:          p.Value,
			OwnerID:        p.OwnerID,
			Media:          media,
			Sound:          p.Sound,
			Likes:          p.Likes,
			Tags:           p.Tags,
			Status:         p.Status,
			IsAllowComment: p.IsAllowComment,
		}
		if !userNotification.NotificationID.IsZero() {
			item.IsRead = userNotification.Status == model.NotificationStatusRead
			item.NotificationID = userNotification.NotificationID.Hex()
		}
		if userID != "" {
			liked := false
			_ = post.PostCacheService().GetCachedIsLikedPost(ctx, item.ID, userID, &liked)
			item.Liked = liked
		}
		pid, _ := bson.ObjectIDFromHex(item.ID)
		totalComments, _ := r.postRepo.GetPostTotalComments(ctx, pid)
		item.TotalComments = int(totalComments)
		return item, nil
	}

	return nil, fmt.Errorf("activity not found")
}
