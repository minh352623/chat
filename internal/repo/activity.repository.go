package repo

import (
	"context"
	"ecom/internal/model"
	chat2 "ecom/internal/service/chat"
	"ecom/pkg/pagination"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IActivityRepository interface {
	ListActivities(ctx context.Context, cursor string, limit int, userID string) (*model.ActivitiesResponse, error)
}

type activityRepository struct {
	db *mongo.Database
}

func NewActivityRepository(db *mongo.Database) IActivityRepository {
	return &activityRepository{db: db}
}

const (
	activityPostCollection     = "posts"
	activityChatRoomCollection = "chat_rooms"
)

func (r *activityRepository) ListActivities(ctx context.Context, cursor string, limit int, userID string) (*model.ActivitiesResponse, error) {
	limit = pagination.GetDefaultLimit(limit, 20, 50)

	cursorAct, err := pagination.DecodeActivitiesCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}

	baseVisibility := bson.M{"$or": []bson.M{
		{"owner_id": userID},
		{"participants": bson.M{"$in": []string{userID}}},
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

	postCur, err := r.db.Collection(activityPostCollection).Find(ctx, postFilter, opts)
	if err != nil {
		return nil, err
	}
	defer postCur.Close(ctx)
	var postDocs []model.Post
	if err := postCur.All(ctx, &postDocs); err != nil {
		return nil, err
	}

	chatCur, err := r.db.Collection(activityChatRoomCollection).Find(ctx, chatFilter, opts)
	if err != nil {
		return nil, err
	}
	defer chatCur.Close(ctx)
	var rawDocs []model.ChatRoom
	var chatDocs []model.ChatRoomResponse
	if err := chatCur.All(ctx, &rawDocs); err != nil {
		return nil, err
	}

	if len(rawDocs) > 0 {
		for _, raw := range rawDocs {
			chatDocs = append(chatDocs, model.ChatRoomResponse{
				ChatRoom: raw,
			})
		}
	}

	if len(chatDocs) > 0 {
		fmt.Println(chatDocs)
		for _, chat := range chatDocs {
			chatRoomUser, err := chat2.ChatRoomUserService().GetNumberOfMessageNew(ctx, chat.ID, userID)
			if err == nil {
				chat.MessageNewCount = &chatRoomUser
			}
		}
	}

	items := make([]model.ActivityItem, 0, len(postDocs)+len(chatDocs))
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
			items = append(items, model.ActivityItem{
				Type:      model.ActivityTypePost,
				ID:        p.ID.Hex(),
				UpdatedAt: p.UpdatedAt,
				Post:      &p,
			})
			pi++
		} else if ci < len(chatDocs) {
			c := chatDocs[ci]
			items = append(items, model.ActivityItem{
				Type:      model.ActivityTypeChat,
				ID:        c.ID,
				UpdatedAt: c.UpdatedAt,
				ChatRoom:  &c,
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

	return &model.ActivitiesResponse{Items: items, HasNext: hasNext, NextCursor: nextCursor}, nil
}
