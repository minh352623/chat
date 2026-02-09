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
	db               *mongo.Database
	postRepo         IPostRepository
	chatRoomUserRepo IChatRoomUserRepository
}

func NewActivityRepository(db *mongo.Database, postRepo IPostRepository, chatRoomUserRepo IChatRoomUserRepository) IActivityRepository {
	return &activityRepository{db: db, postRepo: postRepo, chatRoomUserRepo: chatRoomUserRepo}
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
	// add filter status != Archived
	chatFilter := pagination.BuildCursorFilterStringID(cursorAct, bson.M{"participants": bson.M{"$in": []string{userID}}, "status": bson.M{"$ne": model.RoomStatusArchived}})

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
		postFilter = bson.M{"$and": append([]bson.M{}, postFilter, bson.M{"type": bson.M{"$ne": model.PostReelType}})}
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
			ApiKey:     apiKey,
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
			// Build chat doc from raw model data (not from mappedRoomChat which only has unread rooms)
			chatDoc := vo.ChatRoomResponse{
				ID:                raw.ID,
				Name:              raw.Name,
				Logo:              raw.Logo,
				Participants:      raw.Participants,
				CreatedAt:         raw.CreatedAt,
				UpdatedAt:         raw.UpdatedAt,
				RoomType:          raw.RoomType,
				JoinMode:          raw.JoinMode,
				MessagePermission: raw.MessagePermission,
				OwnerID:           raw.OwnerID,
				InviteLink:        raw.InviteLink,
			}
			// Enrich with unread count and last message if available
			if rc, ok := mappedRoomChat[raw.ID]; ok {
				chatDoc.MessageNewCount = rc.MessageNewCount
				chatDoc.LastMessage = rc.LastMessage
				if rc.LastMessage != nil {
					chatDoc.Description = rc.LastMessage.Content
				}
			}
			chatDocs = append(chatDocs, chatDoc)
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

			// Fetch participants from chat_room_users collection for group rooms
			var participantIDs []string
			var userRole int
			if c.RoomType == model.RoomTypeGroup {
				// Get active members from chat_room_users
				activeStatus := model.StatusActive
				roomMembers, fetchErr := r.chatRoomUserRepo.GetMembersByRoomID(c.ID, &activeStatus)
				if fetchErr == nil && len(roomMembers) > 0 {
					for _, member := range roomMembers {
						participantIDs = append(participantIDs, member.UserID)
						// Get the current user's role
						if member.UserID == userID {
							userRole = member.Role
						}
						// Fetch user info directly by user ID
						userInfo, userErr := user.UserService().GetUserByID(ctx, member.UserID, apiKey)
						if userErr == nil && userInfo != nil {
							members = append(members, &vo.RoleDto{
								ID:   userInfo.ID,
								Name: userInfo.FirstName + " " + userInfo.LastName,
								Slug: member.UserID,
								Logo: userInfo.Avatar,
							})
						}
					}
				} else {
					// FALLBACK: Legacy group rooms without chat_room_users records
					// Use embedded participants and determine role from OwnerID
					participantIDs = c.Participants
					if c.OwnerID == userID {
						userRole = model.RoleOwner
					}
					// Fetch user info for each participant
					for _, memberID := range c.Participants {
						userInfo, userErr := user.UserService().GetUserByID(ctx, memberID, apiKey)
						if userErr == nil && userInfo != nil {
							members = append(members, &vo.RoleDto{
								ID:   userInfo.ID,
								Name: userInfo.FirstName + " " + userInfo.LastName,
								Slug: memberID,
								Logo: userInfo.Avatar,
							})
						}
					}
				}
			} else {
				// For direct rooms, use embedded participants
				participantIDs = c.Participants
				for _, member := range c.Participants {
					if _, ok := mappedChatMembers[member]; ok {
						members = append(members, mappedChatMembers[member])
					}
				}
			}

			items = append(items, vo.ActivityItem{
				Category:        vo.ActivityTypeChat,
				ID:              c.ID,
				UpdatedAt:       c.UpdatedAt,
				Name:            c.Name,
				Media:           media,
				Participants:    participantIDs,
				CreatedAt:       c.CreatedAt,
				MessageNewCount: c.MessageNewCount,
				LastMessage:     c.LastMessage,
				Description:     c.Description,
				Members:         members,
				// Group room specific fields
				RoomType:          c.RoomType,
				JoinMode:          c.JoinMode,
				MessagePermission: c.MessagePermission,
				RoomOwnerID:       c.OwnerID,
				UserRole:          userRole,
				InviteLink:        c.InviteLink,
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
			var participantIDs []string
			var userRole int

			// Fetch participants from chat_room_users for group rooms
			if chat.RoomType == model.RoomTypeGroup {
				activeStatus := model.StatusActive
				roomMembers, memberErr := r.chatRoomUserRepo.GetMembersByRoomID(chat.ID, &activeStatus)
				if memberErr == nil && len(roomMembers) > 0 {
					for _, member := range roomMembers {
						participantIDs = append(participantIDs, member.UserID)
						// Get the current user's role
						if member.UserID == userID {
							userRole = member.Role
						}
						// Fetch user info directly by user ID
						userInfo, userErr := user.UserService().GetUserByID(ctx, member.UserID, apiKey)
						if userErr == nil && userInfo != nil {
							members = append(members, &vo.RoleDto{
								ID:   userInfo.ID,
								Name: userInfo.FirstName + " " + userInfo.LastName,
								Slug: member.UserID,
								Logo: userInfo.Avatar,
							})
						}
					}
				} else {
					// FALLBACK: Legacy group rooms without chat_room_users records
					participantIDs = chat.Participants
					if chat.OwnerID == userID {
						userRole = model.RoleOwner
					}
					for _, memberID := range chat.Participants {
						userInfo, userErr := user.UserService().GetUserByID(ctx, memberID, apiKey)
						if userErr == nil && userInfo != nil {
							members = append(members, &vo.RoleDto{
								ID:   userInfo.ID,
								Name: userInfo.FirstName + " " + userInfo.LastName,
								Slug: memberID,
								Logo: userInfo.Avatar,
							})
						}
					}
				}
			} else {
				// For direct rooms, use embedded participants
				participantIDs = chat.Participants
				for _, member := range chat.Participants {
					exists, userErr := user.UserService().GetRoleBySlug(ctx, member, apiKey)
					if userErr == nil {
						members = append(members, exists)
					}
				}
			}

			resp := &vo.ActivityItem{
				Category:     vo.ActivityTypeChat,
				ID:           chat.ID,
				UpdatedAt:    chat.UpdatedAt,
				CreatedAt:    chat.CreatedAt,
				Name:         chat.Name,
				Participants: participantIDs,
				Media:        media,
				Members:      members,
				// Group room specific fields
				RoomType:          chat.RoomType,
				JoinMode:          chat.JoinMode,
				MessagePermission: chat.MessagePermission,
				RoomOwnerID:       chat.OwnerID,
				UserRole:          userRole,
				InviteLink:        chat.InviteLink,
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
