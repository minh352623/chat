package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	chat2 "ecom/internal/service/chat"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"ecom/pkg/pagination"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/sync/errgroup"
)

type IActivityRepository interface {
	ListActivities(ctx context.Context, cursor string, limit int, userID string, apiKey string, email string) (*vo.ActivitiesResponse, error)
	GetActivityById(ctx context.Context, id string, userID string, apiKey string, email string) (*vo.ActivityItem, error)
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
		postDocs          []model.Post
		chatDocs          []vo.ChatRoomResponse
		err               error
		mappedChatMembers = make(map[string]*vo.RoleDto)
		rawDocs           []model.ChatRoom
		roomChatData      []vo.GetRoomsChatByUserRes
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

	// Parallelize initial data fetching
	g, gCtx := errgroup.WithContext(ctx)

	// Fetch Contacts if apiKey/email present
	g.Go(func() error {
		if apiKey != "" && email != "" {
			am, e := user.UserService().GetAllRolesIsContact(gCtx, apiKey, email)
			if e != nil {
				return e
			}
			allMembers = am
		}
		return nil
	})

	// Fetch Posts
	g.Go(func() error {
		pf := bson.M{"$and": append([]bson.M{}, postFilter, bson.M{"type": bson.M{"$ne": model.PostReelType}})}
		postCur, e := r.db.Collection(activityPostCollection).Find(gCtx, pf, opts)
		if e != nil {
			return e
		}
		defer postCur.Close(gCtx)
		return postCur.All(gCtx, &postDocs)
	})

	// Fetch Chat Rooms
	g.Go(func() error {
		chatCur, e := r.db.Collection(activityChatRoomCollection).Find(gCtx, chatFilter, opts)
		if e != nil {
			return e
		}
		defer chatCur.Close(gCtx)
		return chatCur.All(gCtx, &rawDocs)
	})

	// Fetch Unread Room Data
	g.Go(func() error {
		rd, _ := chat2.ChatInfo().GetRoomsChatByUser(gCtx, vo.GetRoomsChatByUserReq{
			UserID:     userID,
			OnlyUnread: true,
			ApiKey:     apiKey,
		})
		roomChatData = rd
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("initial fetch failed: %w", err)
	}

	// Process initial data
	global.Logger.Info("all members", zap.Any("all_members", allMembers))
	if allMembers != nil {
		for _, member := range *allMembers {
			if member.ID != uuid.Nil {
				mappedChatMembers[member.Slug] = &member
			}
		}
	}

	mappedRoomChat := make(map[string]vo.GetRoomsChatByUserRes)
	for _, rc := range roomChatData {
		mappedRoomChat[rc.ID] = rc
	}

	for _, raw := range rawDocs {
		chatDoc := vo.ChatRoomResponse{
			ID: raw.ID, Name: raw.Name, Logo: raw.Logo, Participants: raw.Participants,
			CreatedAt: raw.CreatedAt, UpdatedAt: raw.UpdatedAt, RoomType: raw.RoomType,
			JoinMode: raw.JoinMode, MessagePermission: raw.MessagePermission,
			OwnerID: raw.OwnerID, InviteLink: raw.InviteLink,
		}
		if rc, ok := mappedRoomChat[raw.ID]; ok {
			chatDoc.MessageNewCount = rc.MessageNewCount
			chatDoc.LastMessage = rc.LastMessage
			if rc.LastMessage != nil {
				chatDoc.Description = rc.LastMessage.Content
			}
		}
		chatDocs = append(chatDocs, chatDoc)
	}

	// Merge and limit
	items := make([]vo.ActivityItem, 0, limit)
	pi, ci := 0, 0
	postIDs := make([]bson.ObjectID, 0)
	ownerIDs := make([]string, 0)
	groupRoomIDs := make([]string, 0)
	directParticipantIDs := make([]string, 0)

	for (pi < len(postDocs) || ci < len(chatDocs)) && len(items) < limit {
		pickPost := false
		if ci >= len(chatDocs) {
			pickPost = true
		} else if pi < len(postDocs) {
			p, c := postDocs[pi], chatDocs[ci]
			if p.UpdatedAt.After(c.UpdatedAt) || (p.UpdatedAt.Equal(c.UpdatedAt) && p.ID.Hex() > c.ID) {
				pickPost = true
			}
		}

		if pickPost {
			p := postDocs[pi]
			items = append(items, vo.ActivityItem{
				Category: vo.ActivityTypePost, ID: p.ID.Hex(), UpdatedAt: p.UpdatedAt, CreatedAt: p.CreatedAt,
				Content: p.Content, Description: p.Content, Title: p.Title, Type: p.Type, Info: p.Info,
				Value: p.Value, OwnerID: p.OwnerID, Media: p.Media, Sound: p.Sound, Likes: p.Likes,
				Tags: p.Tags, Status: p.Status, IsAllowComment: p.IsAllowComment,
			})
			postIDs = append(postIDs, p.ID)
			ownerIDs = append(ownerIDs, p.OwnerID)
			pi++
		} else {
			c := chatDocs[ci]
			items = append(items, vo.ActivityItem{
				Category: vo.ActivityTypeChat, ID: c.ID, UpdatedAt: c.UpdatedAt, Name: c.Name,
				Media: []model.Media{{Type: "image", URL: c.Logo}}, Participants: c.Participants,
				CreatedAt: c.CreatedAt, MessageNewCount: c.MessageNewCount, LastMessage: c.LastMessage,
				Description: c.Description, RoomType: c.RoomType, JoinMode: c.JoinMode,
				MessagePermission: c.MessagePermission, RoomOwnerID: c.OwnerID, InviteLink: c.InviteLink,
			})
			if c.RoomType == model.RoomTypeGroup {
				groupRoomIDs = append(groupRoomIDs, c.ID)
			} else {
				directParticipantIDs = append(directParticipantIDs, c.Participants...)
			}
			ci++
		}
	}

	// 2. Parallel Batch Fetching for Enrichment
	var (
		mappedPostOwners    = make(map[string]*vo.UserDto)
		mappedNotifications = make(map[string]model.Notification)
		mappedUserNotis     = make(map[string]model.UserNotification)
		mappedTotalComments = make(map[bson.ObjectID]int64)
		mappedIsLiked       = make(map[string]bool)

		roomMembersMap    = make(map[string][]*model.ChatRoomUser)
		allParticipantIDs = make([]string, 0)
		mu                sync.Mutex
	)

	eg, egCtx := errgroup.WithContext(ctx)

	// Fetch Post Owners
	if len(ownerIDs) > 0 {
		eg.Go(func() error {
			owners, _ := user.UserService().ListUserByIds(egCtx, ownerIDs, apiKey)
			if owners != nil {
				mu.Lock()
				for i := range *owners {
					mappedPostOwners[(*owners)[i].ID.String()] = &(*owners)[i]
				}
				mu.Unlock()
			}
			return nil
		})
	}

	// Fetch Group Members in Batch
	if len(groupRoomIDs) > 0 {
		eg.Go(func() error {
			activeStatus := model.StatusActive
			for _, rid := range groupRoomIDs {
				rms, _ := r.chatRoomUserRepo.GetMembersByRoomID(rid, apiKey, &activeStatus)
				if len(rms) > 0 {
					mu.Lock()
					roomMembersMap[rid] = rms
					for _, m := range rms {
						allParticipantIDs = append(allParticipantIDs, m.UserID)
					}
					mu.Unlock()
				}
			}
			return nil
		})
	}

	// Fetch Post Metadata (Noti, Likes, Comments)
	if len(postIDs) > 0 {
		eg.Go(func() error {
			notiCur, _ := r.db.Collection("notifications").Find(egCtx, bson.M{"post_id": bson.M{"$in": postIDs}})
			if notiCur != nil {
				var notis []model.Notification
				if notiCur.All(egCtx, &notis) == nil {
					notiIDs := make([]bson.ObjectID, 0, len(notis))
					localNotis := make(map[string]model.Notification)
					for _, n := range notis {
						localNotis[n.PostID.Hex()] = n
						notiIDs = append(notiIDs, n.ID)
					}

					mu.Lock()
					for k, v := range localNotis {
						mappedNotifications[k] = v
					}
					mu.Unlock()

					if len(notiIDs) > 0 {
						unCur, _ := r.db.Collection("user_notifications").Find(egCtx, bson.M{"notification_id": bson.M{"$in": notiIDs}, "user_id": userID})
						if unCur != nil {
							var uns []model.UserNotification
							if unCur.All(egCtx, &uns) == nil {
								mu.Lock()
								for _, un := range uns {
									mappedUserNotis[un.NotificationID.Hex()] = un
								}
								mu.Unlock()
							}
						}
					}
				}
			}
			return nil
		})

		eg.Go(func() error {
			localIsLiked := make(map[string]bool)
			for _, pid := range postIDs {
				liked := false
				_ = post.PostCacheService().GetCachedIsLikedPost(egCtx, pid.Hex(), userID, &liked)
				localIsLiked[pid.Hex()] = liked
			}
			mu.Lock()
			for k, v := range localIsLiked {
				mappedIsLiked[k] = v
			}
			mu.Unlock()
			return nil
		})

		eg.Go(func() error {
			localTotalComments := make(map[bson.ObjectID]int64)
			for _, pid := range postIDs {
				localTotalComments[pid], _ = r.postRepo.GetPostTotalComments(egCtx, pid)
			}
			mu.Lock()
			for k, v := range localTotalComments {
				mappedTotalComments[k] = v
			}
			mu.Unlock()
			return nil
		})
	}

	_ = eg.Wait()
	global.Logger.Info("all participants", zap.Any("all_participants", allParticipantIDs))
	global.Logger.Info("direct participants", zap.Any("direct_participants", directParticipantIDs))
	// Merge direct participants
	allParticipantIDs = append(allParticipantIDs, directParticipantIDs...)

	// 3. Final Batch Fetch for all needed Users (from chat participants)
	// 3. Final Batch Fetch for all needed Users (from chat participants)
	var realUserIDs []string
	for _, id := range allParticipantIDs {
		if _, err := uuid.Parse(id); err == nil {
			realUserIDs = append(realUserIDs, id)
		}
	}

	if len(realUserIDs) > 0 {
		pUsers, err := user.UserService().ListUserByIds(ctx, realUserIDs, apiKey)
		if err != nil {
			global.Logger.Error("failed to list user by ids", zap.Error(err))
			return nil, err
		}
		if pUsers != nil {
			for i := range *pUsers {
				u := (*pUsers)[i]
				roleDto := &vo.RoleDto{
					ID:   u.ID,
					Name: u.FirstName + " " + u.LastName,
					Slug: *u.ExternalID,
					Logo: u.Avatar,
				}
				mappedChatMembers[u.ID.String()] = roleDto
				if u.ExternalID != nil && *u.ExternalID != "" {
					mappedChatMembers[*u.ExternalID] = roleDto
				}
			}
		}
	}

	// 4. Decoration
	for i := range items {
		it := &items[i]
		if it.Category == vo.ActivityTypePost {
			if owner, ok := mappedPostOwners[it.OwnerID]; ok {
				it.Owner = &model.AuthorBaseInfoDto{
					ID: owner.ID, Email: owner.Email, FirstName: owner.FirstName, LastName: owner.LastName, Avatar: owner.Avatar,
				}
			}
			if noti, ok := mappedNotifications[it.ID]; ok {
				if un, unOk := mappedUserNotis[noti.ID.Hex()]; unOk {
					it.IsRead = un.Status == model.NotificationStatusRead
					it.NotificationID = un.NotificationID.Hex()
				}
			}
			it.Liked = mappedIsLiked[it.ID]
			pObjID, _ := bson.ObjectIDFromHex(it.ID)
			it.TotalComments = int(mappedTotalComments[pObjID])
		} else {
			if it.RoomType == model.RoomTypeGroup {
				if rms, ok := roomMembersMap[it.ID]; ok {
					// Reset participants slice to avoid duplication from raw data
					it.Participants = make([]string, 0, len(rms))
					it.Members = make([]*vo.RoleDto, 0, len(rms))

					seen := make(map[string]bool)
					for _, m := range rms {
						if !seen[m.UserID] {
							it.Participants = append(it.Participants, m.UserID)
							seen[m.UserID] = true

							if userInfo, ok := mappedChatMembers[m.UserID]; ok {
								it.Members = append(it.Members, userInfo)
							} else {
								// Try matching UUID if string case differs or just log
								global.Logger.Info("member not found in mapped users", zap.String("userID", m.UserID))
							}
						}

						if m.UserID == userID {
							it.UserRole = m.Role
						}
					}
				}
			} else {
				for _, pID := range it.Participants {
					if m, ok := mappedChatMembers[pID]; ok {
						it.Members = append(it.Members, m)
					}
				}
			}
		}
	}

	hasNext := (pi < len(postDocs) || ci < len(chatDocs))
	var nextCursor string
	if len(items) > 0 {
		last := items[len(items)-1]
		nextCursor, _ = pagination.EncodeCursorForActivities(pagination.CursorInfoForActivities{ID: last.ID, CreatedAt: last.UpdatedAt})
	}

	return &vo.ActivitiesResponse{Items: items, HasNext: hasNext, NextCursor: nextCursor}, nil
}

func (r *activityRepository) GetActivityById(ctx context.Context, id string, userID string, apiKey string, email string) (*vo.ActivityItem, error) {
	postID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		// Not a valid ObjectID, try as a chat room string ID
		return r.getChatActivityById(ctx, id, userID, apiKey, email)
	}
	return r.getPostActivityById(ctx, postID, userID, apiKey)
}

// getChatActivityById fetches a single chat room activity with batch-optimized member loading.
func (r *activityRepository) getChatActivityById(ctx context.Context, id string, userID string, apiKey string, email string) (*vo.ActivityItem, error) {
	var (
		chat              model.ChatRoom
		allMembers        *[]vo.RoleDto
		mappedChatMembers = make(map[string]*vo.RoleDto)
		roomChatData      []vo.GetRoomsChatByUserRes
	)

	// Step 1: Parallel fetch of room, peripheral data, and contacts
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		if err := r.db.Collection(activityChatRoomCollection).FindOne(gCtx, bson.M{"_id": id}).Decode(&chat); err != nil {
			return fmt.Errorf("activity not found")
		}
		return nil
	})

	g.Go(func() error {
		rd, _ := chat2.ChatInfo().GetRoomsChatByUser(gCtx, vo.GetRoomsChatByUserReq{
			UserID:     userID,
			OnlyUnread: false,
			ApiKey:     apiKey,
		})
		roomChatData = rd
		return nil
	})

	g.Go(func() error {
		if apiKey != "" && email != "" {
			am, e := user.UserService().GetAllRolesIsContact(gCtx, apiKey, email)
			if e == nil && am != nil {
				allMembers = am
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	// Step 2: Prepare member mapping from contacts
	if allMembers != nil {
		for _, member := range *allMembers {
			if member.ID != uuid.Nil {
				m := member
				mappedChatMembers[member.Slug] = &m
			}
		}
	}

	// Step 3: Identify required user IDs for batch fetch
	var participantIDs []string
	var userRole int
	realUserIDs := make([]string, 0)

	if chat.RoomType == model.RoomTypeGroup {
		activeStatus := model.StatusActive
		roomMembers, _ := r.chatRoomUserRepo.GetMembersByRoomID(chat.ID, apiKey, &activeStatus)
		for _, m := range roomMembers {
			participantIDs = append(participantIDs, m.UserID)
			if _, err := uuid.Parse(m.UserID); err == nil {
				realUserIDs = append(realUserIDs, m.UserID)
			}
			if m.UserID == userID {
				userRole = m.Role
			}
		}
	} else {
		// One-to-one chat
		participantIDs = chat.Participants
		for _, pID := range chat.Participants {
			if _, err := uuid.Parse(pID); err == nil {
				realUserIDs = append(realUserIDs, pID)
			}
			if pID == chat.OwnerID {
				userRole = model.RoleOwner
			}
		}
	}

	// Step 4: Batch fetch user info and enrich mapping
	if len(realUserIDs) > 0 {
		users, _ := user.UserService().ListUserByIds(ctx, realUserIDs, apiKey)
		if users != nil {
			for i := range *users {
				u := (*users)[i]
				roleDto := &vo.RoleDto{
					ID:   u.ID,
					Name: u.FirstName + " " + u.LastName,
					Slug: *u.ExternalID,
					Logo: u.Avatar,
				}
				mappedChatMembers[u.ID.String()] = roleDto
				if u.ExternalID != nil && *u.ExternalID != "" {
					mappedChatMembers[*u.ExternalID] = roleDto
				}
			}
		}
	}

	// Step 5: Construct final member list with fallbacks
	members := make([]*vo.RoleDto, 0, len(participantIDs))
	for _, pID := range participantIDs {
		if userInfo, ok := mappedChatMembers[pID]; ok {
			members = append(members, userInfo)
		} else if r, err := user.UserService().GetRoleBySlug(ctx, pID, apiKey); err == nil && r != nil {
			members = append(members, r)
		} else {
			members = append(members, &vo.RoleDto{Slug: pID})
		}
	}

	// Step 6: Build response and merge unread/last message data
	resp := &vo.ActivityItem{
		Category: vo.ActivityTypeChat, ID: chat.ID, UpdatedAt: chat.UpdatedAt, CreatedAt: chat.CreatedAt,
		Name: chat.Name, Participants: participantIDs,
		Media: []model.Media{{Type: "image", URL: chat.Logo}}, Members: members,
		RoomType: chat.RoomType, JoinMode: chat.JoinMode, MessagePermission: chat.MessagePermission,
		RoomOwnerID: chat.OwnerID, UserRole: userRole, InviteLink: chat.InviteLink,
	}

	for _, rc := range roomChatData {
		if rc.ID == chat.ID {
			resp.MessageNewCount = rc.MessageNewCount
			resp.LastMessage = rc.LastMessage
			if rc.LastMessage != nil {
				resp.Description = rc.LastMessage.Content
			}
			if rc.Logo != "" {
				resp.Media = []model.Media{{Type: "image", URL: rc.Logo}}
			}
			break
		}
	}

	return resp, nil
}

// getPostActivityById fetches a single post activity with its metadata.
func (r *activityRepository) getPostActivityById(ctx context.Context, postID bson.ObjectID, userID string, apiKey string) (*vo.ActivityItem, error) {
	p, err := r.postRepo.GetPostByID(ctx, postID, userID, apiKey)
	if err != nil || p == nil || p.ID == "" {
		return nil, fmt.Errorf("activity not found")
	}

	media := p.Media
	if media == nil {
		media = make([]model.Media, 0)
	}

	var userNotification model.UserNotification
	var notification model.Notification
	_ = r.db.Collection("notifications").FindOne(ctx, bson.M{"post_id": p.ID}).Decode(&notification)
	_ = r.db.Collection("user_notifications").FindOne(ctx, bson.M{"notification_id": notification.ID, "user_id": userID}).Decode(&userNotification)

	item := &vo.ActivityItem{
		Category: vo.ActivityTypePost, ID: p.ID, UpdatedAt: p.UpdatedAt, CreatedAt: p.CreatedAt,
		Content: p.Content, Description: p.Description, Title: p.Title, Type: p.Type, Info: p.Info,
		Value: p.Value, OwnerID: p.OwnerID, Media: media, Sound: p.Sound, Likes: p.Likes,
		Tags: p.Tags, Status: p.Status, IsAllowComment: p.IsAllowComment,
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
