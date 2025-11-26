package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/pkg/pagination"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

const (
	commentCollection     = "comments"
	commentLikeCollection = "comment_likes"
)

type ICommentRepository interface {
	CreateComment(ctx context.Context, comment *model.Comment) error
	GetCommentByID(ctx context.Context, id bson.ObjectID) (*model.Comment, error)
	UpdateComment(ctx context.Context, id bson.ObjectID, content string) error
	DeleteComment(ctx context.Context, id bson.ObjectID) (model.Comment, error)
	ListCommentsByPostID(ctx context.Context, postID bson.ObjectID, page, pageSize int) ([]*model.Comment, int64, error)
	ListCommentsByPostIDWithCursor(ctx context.Context, postID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	ListCommentsByIDsWithCursor(ctx context.Context, ids []bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	ListRepliesByParentAndReplyToWithCursor(ctx context.Context, parentID bson.ObjectID, replyToID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	LikeComment(ctx context.Context, commentLike *model.CommentLike) (*model.Comment, error)
	UnlikeComment(ctx context.Context, commentID bson.ObjectID, userID string) (*model.Comment, error)
	IsCommentLiked(ctx context.Context, commentID bson.ObjectID, userID string) (bool, error)
	GetCommentLikes(ctx context.Context, commentID bson.ObjectID) (int64, error)
	ListRepliesByCommentID(ctx context.Context, parentID bson.ObjectID, page, pageSize int) ([]*model.Comment, int64, error)
	PinComment(ctx context.Context, commentID bson.ObjectID, userID string) (*time.Time, error)
	UnpinComment(ctx context.Context, commentID bson.ObjectID, userID string) error
	GetPinnedCommentByPostID(ctx context.Context, postID bson.ObjectID) (*model.CommentReply, error)
	ListCommentsByTreeNodes(ctx context.Context, postID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	GetRootCommentByID(ctx context.Context, commentID bson.ObjectID) (*model.CommentTree, error)
	CreateNewCommentTree(ctx context.Context, comment *model.CommentTree) error
	FindDescendantComments(ctx context.Context, comments []model.CommentTree, parentID bson.ObjectID, userID string) []model.RepliedComment
	ListRepliesByParentWithCursorByTreeNodes(ctx context.Context, parentID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error)
	GetCommentByIDTreeNodes(ctx context.Context, id bson.ObjectID) (*model.CommentTree, error)
	GetDescendantComments(ctx context.Context, commentID bson.ObjectID, cursor *string, limit *int) ([]*model.CommentTree, *int64, *string, error)
	CountUnreadComments(ctx context.Context, postID string, userID string, roleSlug string) (int64, string, error)
	GetCommentNotificationByID(ctx context.Context, id bson.ObjectID) (*model.UserNotification, error)
	ListCommentBeforeID(ctx context.Context, fromComment model.Comment, filterComments bson.M, numberOfRecords int64) ([]model.Comment, error)
	ListCommentAfterID(ctx context.Context, fromComment model.Comment, filterComments bson.M, numberOfRecords int64) ([]model.Comment, error)
	RangeCommentsFromCommentID(ctx context.Context, fromCommentID string, filterComments bson.M, numberOfBefore int64, numberOfAfter int64) ([]model.Comment, error)
	CountChildOfComments(ctx context.Context, comments []model.Comment) (map[bson.ObjectID]int64, error)
	ListRepliesByCommentIDs(ctx context.Context, userID string, comments []model.Comment) (map[bson.ObjectID][]model.RepliedComment, error)
	MappedIsLikedComments(ctx context.Context, userID string, comments []model.Comment) (map[bson.ObjectID]bool, error)
	MappedCommentersByComments(ctx context.Context, comments []model.Comment, key string) (map[string]model.AuthorBaseInfoDto, error)
}

type commentRepository struct {
	db *mongo.Database
}

func NewCommentRepo(db *mongo.Database) ICommentRepository {
	return &commentRepository{
		db: db,
	}
}

func (r *commentRepository) CountUnreadComments(ctx context.Context, postID string, userID string, roleSlug string) (int64, string, error) {
	totalUnreadComments := 0
	oldestUnreadCommentID := ""
	var (
		notifications []model.UserNotification
		userComments  []model.Comment
	)

	parsePostID, _ := bson.ObjectIDFromHex(postID)

	currUserComments, err := r.db.Collection(commentCollection).Find(ctx, bson.M{"$and": []bson.M{
		bson.M{"commenter_id": bson.M{
			"$ne": userID,
		}},
		bson.M{"post_id": bson.M{
			"$eq": parsePostID,
		}},
	}})

	if err != nil {
		return 0, "", err
	}
	defer currUserComments.Close(ctx)

	if err = currUserComments.All(ctx, &userComments); err != nil {
		return 0, "", err
	}

	commentIds := make([]bson.ObjectID, 0, len(userComments))
	for _, comment := range userComments {
		commentIds = append(commentIds, comment.ID)
	}

	filterUnreadComments := bson.M{
		"$and": []bson.M{
			bson.M{
				"notification_id": bson.M{
					"$in": commentIds,
				},
			},
			bson.M{
				"$or": []bson.M{
					//bson.M{
					//	"user_id": bson.M{
					//		"$eq": userID,
					//	},
					//},
					bson.M{
						"user_id": bson.M{
							"$eq": roleSlug,
						},
					},
				},
			},
			bson.M{
				"status": bson.M{
					"$eq": "unread",
				},
			},
		},
	}

	opts := options.Find().
		SetSort(bson.M{"created_at": 1})

	cursor, err := r.db.Collection(userNotificationsCollection).Find(ctx, filterUnreadComments, opts)
	if err != nil {
		return 0, "", err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &notifications); err != nil {
		return 0, "", err
	}

	totalUnreadComments = len(notifications)
	if len(notifications) > 0 {
		oldestUnreadCommentID = notifications[0].NotificationID.Hex()
	}
	return int64(totalUnreadComments), oldestUnreadCommentID, nil
}

func (r *commentRepository) GetCommentByIDTreeNodes(ctx context.Context, id bson.ObjectID) (*model.CommentTree, error) {
	var comment model.CommentTree

	err := r.db.Collection(commentTreeCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&comment)

	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *commentRepository) GetDescendantComments(ctx context.Context, commentID bson.ObjectID, cursor *string, limit *int) ([]*model.CommentTree, *int64, *string, error) {
	// First, get the parent comment to get its left and right values
	var (
		parentComment model.CommentTree
		wg            sync.WaitGroup
		err           error
		cursorInfo    *pagination.CursorInfo
		commentsErr   error
		countErr      error
		descendants   []*model.CommentTree
		total         *int64
	)

	err = r.db.Collection(commentTreeCollection).FindOne(
		ctx,
		bson.M{"_id": commentID},
	).Decode(&parentComment)

	paramLimit := pagination.GetDefaultLimit(*limit, 50, 50)
	cursorInfo, err = pagination.DecodeCursor(*cursor)
	filter := pagination.BuildCursorFilter(cursorInfo, bson.M{
		"comment_left":  bson.M{"$gt": parentComment.CommentLeft},
		"comment_right": bson.M{"$lt": parentComment.CommentRight},
	})
	opts := options.Find().SetSort(bson.D{{"comment_left", 1}, {"_id", -1}}).SetLimit(int64(paramLimit + 1))

	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to find parent comment: %w", err)
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		curr, err := r.db.Collection(commentTreeCollection).Find(
			ctx,
			filter,
			opts,
		)

		if err != nil {
			commentsErr = err
			return
		}

		defer curr.Close(ctx)

		if err := curr.All(ctx, &descendants); err != nil {
			commentsErr = err
			return
		}

		fmt.Println(descendants)
	}()
	go func() {
		defer wg.Done()
		countRes, err := r.db.Collection(commentTreeCollection).CountDocuments(ctx, filter)

		if err != nil {
			countErr = err
			return
		}
		total = &countRes
	}()
	wg.Wait()

	if commentsErr != nil {
		return nil, nil, nil, fmt.Errorf("failed to find descendant comments: %w", commentsErr)
	}

	if countErr != nil {
		return nil, nil, nil, fmt.Errorf("failed to count descendant comments: %w", countErr)
	}

	hasNext := len(descendants) > paramLimit
	res := descendants
	if hasNext {
		res = descendants[:paramLimit]
	}

	var nextCursor string
	if hasNext && len(descendants) > 0 {
		last := descendants[len(descendants)-1]
		next, _ := pagination.EncodeCursor(pagination.CursorInfo{ID: last.ID, CreatedAt: last.CreatedAt})
		nextCursor = next
	}

	fmt.Println(total, nextCursor, "nextCursor")

	return res, total, &nextCursor, nil
}

func (r *commentRepository) ListRepliesByParentWithCursorByTreeNodes(ctx context.Context, parentID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	parentComment, err := r.GetCommentByIDTreeNodes(ctx, parentID)
	if err != nil {
		return nil, err
	}
	childComments, total, nextCursor, _ := r.GetDescendantComments(ctx, parentComment.ID, &cursor, &limit)

	var (
		commenters       []model.AuthorBaseInfoDto
		mappedCommenters = make(map[string]model.AuthorBaseInfoDto)
	)
	var docs []*model.CommentTree
	if len(childComments) > 0 {
		docs = childComments
	}
	hasNext := false
	if nextCursor != nil {
		hasNext = true
	}

	ids := make([]bson.ObjectID, 0, len(docs))
	commenterIds := make([]string, 0)
	for _, d := range docs {
		ids = append(ids, d.ID)
		commenterIds = append(commenterIds, d.CommenterID)
	}

	if len(commenterIds) > 0 {
		users, err := user.UserService().ListUserByIds(ctx, commenterIds, key)
		if err != nil {
			return nil, err
		}
		dataBytes, err := json.Marshal(users)
		if err != nil {
			global.Logger.Error("GetUserByIDs", zap.Error(err))
			return nil, err
		}
		err = json.Unmarshal(dataBytes, &commenters)

		for _, commenter := range commenters {
			mappedCommenters[commenter.ID.String()] = commenter
		}
	}

	liked := make(map[bson.ObjectID]bool)
	if userID != "" && len(ids) > 0 {
		type likeDoc struct {
			CommentID bson.ObjectID `bson:"comment_id"`
		}
		lcur, lerr := r.db.Collection(commentLikeCollection).Find(ctx, bson.M{"user_id": userID, "comment_id": bson.M{"$in": ids}}, options.Find().SetProjection(bson.M{"comment_id": 1}))
		if lerr == nil {
			defer lcur.Close(ctx)
			for lcur.Next(ctx) {
				var ld likeDoc
				if err = lcur.Decode(&ld); err != nil {
					return nil, err
				}
				liked[ld.CommentID] = true
			}
			if err = lcur.Err(); err != nil {
				return nil, err
			}
		}
	}

	res := make([]model.CommentReply, 0, len(docs))
	for _, c := range docs {
		cr := model.CommentReply{
			ID:               c.ID,
			PostID:           c.PostID,
			CommenterID:      c.CommenterID,
			Content:          c.Content,
			Likes:            c.Likes,
			Commenter:        mappedCommenters[c.CommenterID],
			ParentCommentID:  &parentID,
			ReplyToCommentID: &parentID,
			CreatedAt:        c.CreatedAt,
			UpdatedAt:        c.UpdatedAt,
			Liked:            liked[c.ID],
		}
		if cr.TimePin != nil && !c.TimePin.IsZero() {
			cr.TimePin = c.TimePin
		}
		res = append(res, cr)
	}

	return &model.CommentCursorResponse{Comments: res, TotalCount: *total, HasNext: hasNext, NextCursor: *nextCursor}, nil
}

func filterAndMapRootComments(comments []model.CommentTree) map[bson.ObjectID]model.CommentTree {
	rootComments := make(map[bson.ObjectID]model.CommentTree)

	for i := range comments {
		// A comment is a root if it has no parent or its parent ID is zero
		if comments[i].ParentCommentID == nil || comments[i].ParentCommentID.IsZero() {
			rootComments[comments[i].ID] = comments[i]
		}
	}

	return rootComments
}

func (r *commentRepository) FindDescendantComments(ctx context.Context, comments []model.CommentTree, parentID bson.ObjectID, userID string) []model.RepliedComment {
	// Find the parent comment
	var parent *model.CommentTree
	for i := range comments {
		if comments[i].ID == parentID {
			parent = &comments[i]
			break
		}
	}
	if parent == nil {
		return nil
	}

	// Find all descendants
	var descendants []model.RepliedComment
	for i := range comments {
		if comments[i].CommentLeft > parent.CommentLeft &&
			comments[i].CommentRight < parent.CommentRight {

			isLiked, _ := r.IsCommentLiked(ctx, comments[i].ID, userID)

			descendants = append(descendants, model.RepliedComment{
				ID:               comments[i].ID,
				PostID:           comments[i].PostID,
				CommenterID:      comments[i].CommenterID,
				Content:          comments[i].Content,
				Likes:            comments[i].Likes,
				ParentCommentID:  comments[i].ParentCommentID,
				ReplyToCommentID: comments[i].ParentCommentID,
				TimePin:          comments[i].TimePin,
				CreatedAt:        comments[i].CreatedAt,
				UpdatedAt:        comments[i].UpdatedAt,
				Liked:            isLiked,
				CommentLeft:      comments[i].CommentLeft,
				CommentRight:     comments[i].CommentRight,
			})
		}
	}
	return descendants
}

func (r *commentRepository) GetRootCommentByID(ctx context.Context, commentID bson.ObjectID) (*model.CommentTree, error) {
	pipeline := mongo.Pipeline{
		// Step 1: Match the target comment
		bson.D{{Key: "$match", Value: bson.M{"_id": commentID}}},

		// Step 2: Lookup ancestors using Nested Set Model
		bson.D{{Key: "$lookup", Value: bson.M{
			"from": commentTreeCollection,
			"let": bson.M{
				"target_post_id": "$post_id",
				"target_left":    "$comment_left",
				"target_right":   "$comment_right",
			},
			"pipeline": mongo.Pipeline{
				bson.D{{Key: "$match", Value: bson.M{
					"$expr": bson.M{
						"$and": []bson.M{
							{"$eq": []interface{}{"$post_id", "$$target_post_id"}},
							{"$lt": []interface{}{"$comment_left", "$$target_left"}},
							{"$gt": []interface{}{"$comment_right", "$$target_right"}},
							{"$not": bson.M{"$ifNull": []interface{}{"$parent_comment_id", false}}},
						},
					},
				}}},
				bson.D{{Key: "$sort", Value: bson.M{"comment_left": 1}}},
				bson.D{{Key: "$limit", Value: 1}},
			},
			"as": "ancestors",
		}}},

		// Step 3: Project the result
		bson.D{{Key: "$project", Value: bson.M{
			"root": bson.M{
				"$cond": bson.M{
					"if":   bson.M{"$gt": []interface{}{bson.M{"$size": "$ancestors"}, 0}},
					"then": bson.M{"$arrayElemAt": []interface{}{"$ancestors", 0}},
					"else": "$$ROOT", // If no ancestor, return self as root
				},
			},
		}}},
	}

	cursor, err := r.db.Collection(commentTreeCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to execute aggregation: %w", err)
	}
	defer cursor.Close(ctx)

	var result struct {
		Root model.CommentTree `bson:"root"`
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode result: %w", err)
		}
		return &result.Root, nil
	}

	return nil, fmt.Errorf("comment not found")
}

func (r *commentRepository) CreateNewCommentTree(ctx context.Context, comment *model.CommentTree) error {
	if comment.ID.IsZero() {
		comment.ID = bson.NewObjectID()
	}
	comment.Likes = 0

	// Calculate lft and rgt values using Nested Set Model
	var rightValue int

	if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
		// Inserting as a child of an existing comment
		var parentComment model.CommentTree
		err := r.db.Collection(commentTreeCollection).FindOne(ctx, bson.M{
			"_id":     comment.ParentCommentID,
			"post_id": comment.PostID,
		}).Decode(&parentComment)
		if err != nil {
			return fmt.Errorf("parent comment not found: %w", err)
		}

		rightValue = parentComment.CommentRight

		// Make space for the new node by updating existing nodes
		// Update all nodes with CommentRight >= rightValue
		_, err = r.db.Collection(commentTreeCollection).UpdateMany(ctx,
			bson.M{
				"post_id":       comment.PostID,
				"comment_right": bson.M{"$gte": rightValue},
			},
			bson.M{"$inc": bson.M{"comment_right": 2}},
		)
		if err != nil {
			return fmt.Errorf("failed to update rgt values: %w", err)
		}

		// Update all nodes with lft > rightValue
		_, err = r.db.Collection(commentTreeCollection).UpdateMany(ctx,
			bson.M{
				"post_id":      comment.PostID,
				"comment_left": bson.M{"$gt": rightValue},
			},
			bson.M{"$inc": bson.M{"comment_left": 2}},
		)
		if err != nil {
			return fmt.Errorf("failed to update lft values: %w", err)
		}
	} else {
		// Inserting as a root-level comment
		var maxRightComment model.CommentTree
		err := r.db.Collection(commentTreeCollection).FindOne(ctx,
			bson.M{"post_id": comment.PostID},
			options.FindOne().SetSort(bson.M{"comment_right": -1}),
		).Decode(&maxRightComment)

		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				rightValue = 1
			} else {
				return fmt.Errorf("failed to find max comment_right: %w", err)
			}
		} else {
			rightValue = maxRightComment.CommentRight + 1
		}
	}

	comment.CommentLeft = rightValue
	comment.CommentRight = rightValue + 1

	_, err := r.db.Collection(commentTreeCollection).InsertOne(ctx, comment)
	return err
}

// Returns only root-level comments and their immediate children, optimized with hierarchical ordering
func (r *commentRepository) ListCommentsByTreeNodes(ctx context.Context, postID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	var (
		wg                    sync.WaitGroup
		comments              []model.CommentTree
		mappedAllComments     map[bson.ObjectID]model.CommentTree
		mappedAllRootComments map[bson.ObjectID]model.CommentTree
		commentReplies        []model.CommentReply
		commenterIds          []string
		commenters            []*model.AuthorBaseInfoDto
		totalCommentCount     int64
		err                   error
		cursorDb              *mongo.Cursor
	)

	// Apply cursor pagination
	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}

	// Get all comments with cursor pagination by post_id
	filter := pagination.BuildCursorFilter(cursorInfo, bson.M{
		"post_id": postID,
	})

	// Sort by comment_left for hierarchical ordering (Nested Set Model benefit)
	opts := options.Find().
		SetSort(bson.D{{"comment_left", 1}, {"_id", 1}}).
		SetLimit(int64(limit + 1))

	wg.Add(1)
	go func() {
		defer wg.Done()
		cursorDb, err = r.db.Collection(commentTreeCollection).Find(ctx, filter, opts)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, err
	}

	defer func(cursorDb *mongo.Cursor, ctx context.Context) {
		err := cursorDb.Close(ctx)
		if err != nil {
			global.Logger.Error("Failed to close cursor", zap.Error(err))
		}
	}(cursorDb, ctx)

	if err = cursorDb.All(ctx, &comments); err != nil {
		return nil, err
	}

	hasNext := len(comments) > limit
	if hasNext {
		comments = comments[:limit]
	}

	totalCommentCount += int64(len(comments))

	// Collect unique commenter IDs and comment IDs
	mappedCommenterIds := make(map[string]bool)
	commentIDs := make([]bson.ObjectID, 0, len(comments))
	mappedAllComments = make(map[bson.ObjectID]model.CommentTree)
	mappedAllRootComments = filterAndMapRootComments(comments)

	// Map commenter IDs to comments
	for _, comment := range comments {
		var timePin *time.Time
		if comment.TimePin == nil || comment.TimePin.IsZero() {
			comment.TimePin = timePin
		}

		mappedAllComments[comment.ID] = comment
		if !mappedCommenterIds[comment.CommenterID] {
			mappedCommenterIds[comment.CommenterID] = true
			commenterIds = append(commenterIds, comment.CommenterID)
		}
		commentIDs = append(commentIDs, comment.ID)
	}

	// Batch count replies for each comment using Nested Set Model
	// Count = (rgt - lft - 1) / 2 for each comment
	repliesByParent := make(map[bson.ObjectID][]model.RepliedComment)
	if len(commentIDs) > 0 {
		var allReplied []model.RepliedComment

		replyToIDs := make([]bson.ObjectID, 0, len(allReplied))
		replyToIDSeen := make(map[bson.ObjectID]bool)

		for _, commentId := range commentIDs {
			if _, ok := mappedAllRootComments[commentId]; ok {
				childComments := r.FindDescendantComments(ctx, comments, commentId, userID)
				if len(childComments) > 0 {
					for _, rc := range childComments {
						if rc.ParentCommentID != nil && !rc.ParentCommentID.IsZero() && !replyToIDSeen[*rc.ParentCommentID] {
							replyToIDSeen[*rc.ParentCommentID] = true
							replyToIDs = append(replyToIDs, *rc.ParentCommentID)

						}

						rc.ReplyToComment = model.ReplyToComment{
							ID:               mappedAllComments[*rc.ParentCommentID].ID,
							PostID:           mappedAllComments[*rc.ParentCommentID].PostID,
							CommenterID:      mappedAllComments[*rc.ParentCommentID].CommenterID,
							Content:          mappedAllComments[*rc.ParentCommentID].Content,
							Likes:            mappedAllComments[*rc.ParentCommentID].Likes,
							ParentCommentID:  mappedAllComments[*rc.ParentCommentID].ParentCommentID,
							ReplyToCommentID: mappedAllComments[*rc.ParentCommentID].ParentCommentID,
							TimePin:          mappedAllComments[*rc.ParentCommentID].TimePin,
							CreatedAt:        mappedAllComments[*rc.ParentCommentID].CreatedAt,
							UpdatedAt:        mappedAllComments[*rc.ParentCommentID].UpdatedAt,
						}
						fmt.Println(rc.Content, rc.ReplyToComment.Content, *rc.ParentCommentID)

						repliesByParent[commentId] = append(repliesByParent[commentId], rc)
					}
					fmt.Println(len(childComments), "Number of child")
					allReplied = append(allReplied, childComments...)
				}
			}
		}
	}

	// Batch fetch liked status for main comments
	likedMap := make(map[bson.ObjectID]bool)
	if userID != "" && len(commentIDs) > 0 {
		type likeDoc struct {
			CommentID bson.ObjectID `bson:"comment_id"`
		}
		lcur, lerr := r.db.Collection(commentLikeCollection).Find(
			ctx,
			bson.M{
				"user_id":    userID,
				"comment_id": bson.M{"$in": commentIDs},
			},
			options.Find().SetProjection(bson.M{"comment_id": 1}),
		)
		if lerr == nil {
			defer lcur.Close(ctx)
			for lcur.Next(ctx) {
				var ld likeDoc
				if err = lcur.Decode(&ld); err != nil {
					return nil, err
				}
				likedMap[ld.CommentID] = true
			}
			if err = lcur.Err(); err != nil {
				return nil, err
			}
		}
	}

	// Build comment replies with all nested data
	for _, comment := range comments {
		replies := repliesByParent[comment.ID]

		commentReply := model.CommentReply{
			ID:              comment.ID,
			PostID:          comment.PostID,
			CommenterID:     comment.CommenterID,
			Content:         comment.Content,
			Likes:           comment.Likes,
			Replies:         int64((comment.CommentRight - comment.CommentLeft - 1) / 2),
			RepliedComments: replies,
			CreatedAt:       comment.CreatedAt,
			UpdatedAt:       comment.UpdatedAt,
			Liked:           likedMap[comment.ID],
		}

		if comment.TimePin != nil && !comment.TimePin.IsZero() {
			commentReply.TimePin = comment.TimePin
		}
		if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
			commentReply.ParentCommentID = comment.ParentCommentID
			replyTo := mappedAllComments[*commentReply.ParentCommentID]
			commentReply.ReplyToComment = &model.ReplyToComment{
				ID:               replyTo.ID,
				PostID:           replyTo.PostID,
				CommenterID:      replyTo.CommenterID,
				Content:          replyTo.Content,
				Likes:            replyTo.Likes,
				ParentCommentID:  replyTo.ParentCommentID,
				ReplyToCommentID: replyTo.ParentCommentID,
				TimePin:          replyTo.TimePin,
				CreatedAt:        replyTo.CreatedAt,
				UpdatedAt:        replyTo.UpdatedAt,
			}
		}

		if commentReply.ParentCommentID == nil {
			commentReplies = append(commentReplies, commentReply)
		}
	}

	// Batch fetch user data
	if len(commenterIds) > 0 {
		users, err := user.UserService().ListUserByIds(ctx, commenterIds, key)
		if err != nil {
			return nil, err
		}
		dataBytes, err := json.Marshal(users)
		if err != nil {
			global.Logger.Error("GetUserByIDs", zap.Error(err))
			return nil, err
		}
		err = json.Unmarshal(dataBytes, &commenters)
		if err != nil {
			return nil, err
		}
	}

	// Map commenters to comments
	mappedCommenters := make(map[string]model.AuthorBaseInfoDto)
	if len(commenters) > 0 {
		for _, commenter := range commenters {
			mappedCommenters[commenter.ID.String()] = *commenter
		}

		// Assign commenters to main comments and replied comments
		for i := range commentReplies {
			if commenter, ok := mappedCommenters[commentReplies[i].CommenterID]; ok {
				commentReplies[i].Commenter = commenter

				// Assign commenters to replied comments
				if commentReplies[i].RepliedComments != nil {
					for j := range commentReplies[i].RepliedComments {
						if rcCommenter, rcOk := mappedCommenters[commentReplies[i].RepliedComments[j].CommenterID]; rcOk {
							commentReplies[i].RepliedComments[j].Commenter = rcCommenter

							// Assign commenter to reply_to_comment
							replyToComment := commentReplies[i].RepliedComments[j].ReplyToComment
							if rtcCommenter, rtcOk := mappedCommenters[replyToComment.CommenterID]; rtcOk {
								commentReplies[i].RepliedComments[j].ReplyToComment.Commenter = rtcCommenter
							}
						}
					}
				}

				if commentReplies[i].ReplyToComment != nil {
					if rtcCommenter, rtcOk := mappedCommenters[commentReplies[i].ReplyToComment.CommenterID]; rtcOk {
						commentReplies[i].ReplyToComment.Commenter = rtcCommenter
					}
				}
			}
		}

		// Sort comments: pinned first, then by comment_left (hierarchical order)
		sort.Slice(commentReplies, func(i, j int) bool {
			if commentReplies[i].TimePin != nil && commentReplies[j].TimePin != nil {
				return commentReplies[i].TimePin.Before(*commentReplies[j].TimePin)
			} else if commentReplies[i].TimePin != nil {
				return true
			} else if commentReplies[j].TimePin != nil {
				return false
			}
			return commentReplies[i].CreatedAt.After(commentReplies[j].CreatedAt)
		})
	}

	// Generate next cursor
	var nextCursor string
	if hasNext && len(commentReplies) > 0 {
		lastComment := commentReplies[len(commentReplies)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastComment.ID,
			CreatedAt: lastComment.CreatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	return &model.CommentCursorResponse{
		Comments:   commentReplies,
		TotalCount: totalCommentCount,
		HasNext:    hasNext,
		NextCursor: nextCursor,
	}, nil
}

func (r *commentRepository) CreateComment(ctx context.Context, comment *model.Comment) error {
	if comment.ID.IsZero() {
		comment.ID = bson.NewObjectID()
	}
	comment.Likes = 0

	_, err := r.db.Collection(commentCollection).InsertOne(ctx, comment)
	return err
}

func (r *commentRepository) GetCommentNotificationByID(ctx context.Context, id bson.ObjectID) (*model.UserNotification, error) {
	var userNotification model.UserNotification

	err := r.db.Collection(userNotificationsCollection).FindOne(ctx, bson.M{"notification_id": id}).Decode(&userNotification)

	if err != nil {
		return nil, err
	}
	return &userNotification, nil
}

func (r *commentRepository) GetCommentByID(ctx context.Context, id bson.ObjectID) (*model.Comment, error) {
	var comment model.Comment

	err := r.db.Collection(commentCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&comment)

	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *commentRepository) UpdateComment(ctx context.Context, id bson.ObjectID, content string) error {
	_, err := r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$set": bson.M{
				"content":    content,
				"updated_at": time.Now(),
			},
		},
	)
	return err
}

func (r *commentRepository) DeleteComment(ctx context.Context, id bson.ObjectID) (model.Comment, error) {
	_, err := r.db.Collection(commentCollection).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return model.Comment{}, err
	}
	_, err = r.db.Collection(commentLikeCollection).DeleteMany(ctx, bson.M{"comment_id": id})
	if err != nil {
		return model.Comment{}, err
	}
	_, err = r.db.Collection(commentCollection).DeleteMany(ctx, bson.M{"parent_comment_id": id})
	if err != nil {
		return model.Comment{}, err
	}
	return model.Comment{}, err
}

func (r *commentRepository) ListCommentsByPostID(ctx context.Context, postID bson.ObjectID, page, pageSize int) ([]*model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	skip := (page - 1) * pageSize

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize))

	cursor, err := r.db.Collection(commentCollection).Find(
		ctx,
		bson.M{"post_id": postID},
		opts,
	)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var comments []*model.Comment
	if err = cursor.All(ctx, &comments); err != nil {
		return nil, 0, err
	}

	count, err := r.db.Collection(commentCollection).CountDocuments(ctx, bson.M{"post_id": postID})
	if err != nil {
		return nil, 0, err
	}

	return comments, count, nil
}

func (r *commentRepository) ListCommentBeforeID(ctx context.Context, fromComment model.Comment, filterComments bson.M, numberOfRecords int64) ([]model.Comment, error) {
	startFilter := bson.M{
		"$and": []bson.M{
			filterComments,
			{"created_at": bson.M{"$gt": fromComment.CreatedAt}},
			{"_id": bson.M{"$ne": fromComment.ID}},
		},
	}

	startOpts := options.Find().
		SetSort(bson.D{{"created_at", 1}, {"_id", 1}}).
		SetLimit(numberOfRecords)

	startCursor, err := r.db.Collection(commentCollection).Find(ctx, startFilter, startOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch start comments: %w", err)
	}
	defer startCursor.Close(ctx)

	var startComments []model.Comment
	if err = startCursor.All(ctx, &startComments); err != nil {
		return nil, fmt.Errorf("failed to decode start comments: %w", err)
	}

	return startComments, nil
}

func (r *commentRepository) ListCommentAfterID(ctx context.Context, fromComment model.Comment, filterComments bson.M, numberOfRecords int64) ([]model.Comment, error) {
	endFilter := bson.M{
		"$and": []bson.M{
			filterComments,
			{"created_at": bson.M{"$lt": fromComment.CreatedAt}},
			{"_id": bson.M{"$ne": fromComment.ID}},
		},
	}

	endOpts := options.Find().
		SetSort(bson.D{{"created_at", -1}, {"_id", -1}}).
		SetLimit(numberOfRecords)

	endCursor, err := r.db.Collection(commentCollection).Find(ctx, endFilter, endOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch end comments: %w", err)
	}
	defer endCursor.Close(ctx)

	var endComments []model.Comment
	if err = endCursor.All(ctx, &endComments); err != nil {
		return nil, fmt.Errorf("failed to decode end comments: %w", err)
	}

	return endComments, nil
}

func (r *commentRepository) RangeCommentsFromCommentID(ctx context.Context, fromCommentID string, filterComments bson.M, numberOfBefore int64, numberOfAfter int64) ([]model.Comment, error) {
	var allComment []model.Comment
	fromCommentId, err := bson.ObjectIDFromHex(fromCommentID)
	if err != nil {
		return nil, fmt.Errorf("invalid from_comment_id: %w", err)
	}

	fromComment, err := r.GetCommentByID(ctx, fromCommentId)
	if err != nil {
		return nil, fmt.Errorf("failed to find from_comment: %w", err)
	}
	if numberOfBefore > 0 {
		startComments, err := r.ListCommentBeforeID(ctx, *fromComment, filterComments, numberOfBefore)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch start comments: %w", err)
		}
		allComment = append(allComment, startComments...)
	}
	allComment = append(allComment, *fromComment)
	if numberOfAfter > 0 {
		endComments, err := r.ListCommentAfterID(ctx, *fromComment, filterComments, numberOfAfter)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch end comments: %w", err)
		}
		allComment = append(allComment, endComments...)
	}

	return allComment, nil
}

func (r *commentRepository) CountChildOfComments(ctx context.Context, comments []model.Comment) (map[bson.ObjectID]int64, error) {
	commentIDs := make([]bson.ObjectID, 0, len(comments))
	for _, comment := range comments {
		commentIDs = append(commentIDs, comment.ID)
	}

	countsByParent := make(map[bson.ObjectID]int64)
	type countRes struct {
		ID    bson.ObjectID `bson:"_id"`
		Count int64         `bson:"count"`
	}

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"parent_comment_id": bson.M{"$in": commentIDs},
		}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id":   "$parent_comment_id",
			"count": bson.M{"$sum": 1},
		}}},
	}
	aggCur, aggErr := r.db.Collection(commentCollection).Aggregate(ctx, pipeline)
	if aggErr != nil {
		return nil, aggErr
	}
	defer aggCur.Close(ctx)
	for aggCur.Next(ctx) {
		var res countRes
		if err := aggCur.Decode(&res); err != nil {
			return nil, err
		}
		countsByParent[res.ID] = res.Count
	}
	if err := aggCur.Err(); err != nil {
		return nil, err
	}
	return countsByParent, nil
}

func (r *commentRepository) ListRepliesByCommentIDs(ctx context.Context, userID string, comments []model.Comment) (map[bson.ObjectID][]model.RepliedComment, error) {
	var commenterIds []string
	mappedCommenterIds := make(map[string]bool)

	commentIDs := make([]bson.ObjectID, 0, len(comments))
	for _, comment := range comments {
		if !mappedCommenterIds[comment.CommenterID] {
			mappedCommenterIds[comment.CommenterID] = true
			commenterIds = append(commenterIds, comment.CommenterID)
		}
		commentIDs = append(commentIDs, comment.ID)
	}

	repliesByParent := make(map[bson.ObjectID][]model.RepliedComment)
	rcur, rerr := r.db.Collection(commentCollection).Find(
		ctx,
		bson.M{
			"parent_comment_id":   bson.M{"$in": commentIDs},
			"reply_to_comment_id": bson.M{"$exists": true},
		},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}, {Key: "_id", Value: 1}}),
	)
	if rerr != nil {
		return nil, rerr
	}
	defer rcur.Close(ctx)
	var allReplied []model.RepliedComment
	if err := rcur.All(ctx, &allReplied); err != nil {
		return nil, err
	}

	repliedIDs := make([]bson.ObjectID, 0, len(allReplied))
	replyToIDs := make([]bson.ObjectID, 0, len(allReplied))
	replyToIDSeen := make(map[bson.ObjectID]bool)
	countsByReplyTo := make(map[bson.ObjectID]int64)

	for _, rc := range allReplied {
		repliedIDs = append(repliedIDs, rc.ID)
		if !rc.ReplyToCommentID.IsZero() && !replyToIDSeen[*rc.ReplyToCommentID] {
			replyToIDSeen[*rc.ReplyToCommentID] = true
			replyToIDs = append(replyToIDs, *rc.ReplyToCommentID)
		}
	}

	if len(repliedIDs) > 0 {
		pipeline2 := mongo.Pipeline{
			bson.D{{Key: "$match", Value: bson.M{
				"reply_to_comment_id": bson.M{"$in": repliedIDs},
			}}},
			bson.D{{Key: "$group", Value: bson.M{
				"_id":   "$reply_to_comment_id",
				"count": bson.M{"$sum": 1},
			}}},
		}
		aggCur2, aggErr2 := r.db.Collection(commentCollection).Aggregate(ctx, pipeline2)
		if aggErr2 != nil {
			return nil, aggErr2
		}
		defer aggCur2.Close(ctx)

		type countRes struct {
			ID    bson.ObjectID `bson:"_id"`
			Count int64         `bson:"count"`
		}
		for aggCur2.Next(ctx) {
			var res countRes
			if err := aggCur2.Decode(&res); err != nil {
				return nil, err
			}
			countsByReplyTo[res.ID] = res.Count
		}
		if err := aggCur2.Err(); err != nil {
			return nil, err
		}
	}

	replyToMap := make(map[bson.ObjectID]model.ReplyToComment)
	if len(replyToIDs) > 0 {
		rtCur, rtErr := r.db.Collection(commentCollection).Find(ctx, bson.M{"_id": bson.M{"$in": replyToIDs}})
		if rtErr != nil {
			return nil, rtErr
		}
		defer rtCur.Close(ctx)
		for rtCur.Next(ctx) {
			var cm model.ReplyToComment
			if err := rtCur.Decode(&cm); err != nil {
				return nil, err
			}
			replyToMap[cm.ID] = cm
			if cm.CommenterID != "" && !mappedCommenterIds[cm.CommenterID] {
				mappedCommenterIds[cm.CommenterID] = true
				commenterIds = append(commenterIds, cm.CommenterID)
			}
		}
		if err := rtCur.Err(); err != nil {
			return nil, err
		}
	}

	for _, rc := range allReplied {
		var timePin *time.Time
		if rc.TimePin == nil || rc.TimePin.IsZero() {
			rc.TimePin = timePin
		}
		rc.Replies = countsByReplyTo[rc.ID]
		if rc.CommenterID != "" && !mappedCommenterIds[rc.CommenterID] {
			mappedCommenterIds[rc.CommenterID] = true
			commenterIds = append(commenterIds, rc.CommenterID)
		}
		if !rc.ReplyToCommentID.IsZero() {
			if rtc, ok := replyToMap[*rc.ReplyToCommentID]; ok {
				rc.ReplyToComment = model.ReplyToComment{
					ID:               rtc.ID,
					PostID:           rtc.PostID,
					CommenterID:      rtc.CommenterID,
					Content:          rtc.Content,
					Likes:            rtc.Likes,
					ParentCommentID:  rtc.ParentCommentID,
					ReplyToCommentID: rtc.ReplyToCommentID,
					CreatedAt:        rtc.CreatedAt,
					UpdatedAt:        rtc.UpdatedAt,
					Commenter:        rtc.Commenter,
				}

				if rtc.TimePin != nil && !rtc.TimePin.IsZero() {
					rc.ReplyToComment.TimePin = rtc.TimePin
				}
			}
		}
		isLiked, _ := r.IsCommentLiked(ctx, rc.ID, userID)
		rc.Liked = isLiked
		repliesByParent[*rc.ParentCommentID] = append(repliesByParent[*rc.ParentCommentID], rc)
	}

	return repliesByParent, nil
}

func (r *commentRepository) MappedIsLikedComments(ctx context.Context, userID string, comments []model.Comment) (map[bson.ObjectID]bool, error) {
	likedMap := make(map[bson.ObjectID]bool)
	commentIDs := make([]bson.ObjectID, 0, len(comments))
	for _, comment := range comments {
		commentIDs = append(commentIDs, comment.ID)
	}

	type likeDoc struct {
		CommentID bson.ObjectID `bson:"comment_id"`
	}
	lcur, lerr := r.db.Collection(commentLikeCollection).Find(
		ctx,
		bson.M{
			"user_id":    userID,
			"comment_id": bson.M{"$in": commentIDs},
		},
		options.Find().SetProjection(bson.M{"comment_id": 1}),
	)
	if lerr == nil {
		defer lcur.Close(ctx)
		for lcur.Next(ctx) {
			var ld likeDoc
			if err := lcur.Decode(&ld); err != nil {
				return nil, err
			}
			likedMap[ld.CommentID] = true
		}
		if err := lcur.Err(); err != nil {
			return nil, err
		}
	}
	return likedMap, nil
}

func (r *commentRepository) MappedCommentersByComments(ctx context.Context, comments []model.Comment, key string) (map[string]model.AuthorBaseInfoDto, error) {
	var (
		commenterIds []string
		commenters   []*model.AuthorBaseInfoDto
	)
	mappedCommenterIds := make(map[string]bool)
	mappedCommenters := make(map[string]model.AuthorBaseInfoDto)
	for _, comment := range comments {
		if !mappedCommenterIds[comment.CommenterID] {
			mappedCommenterIds[comment.CommenterID] = true
			commenterIds = append(commenterIds, comment.CommenterID)
		}
	}
	users, err := user.UserService().ListUserByIds(ctx, commenterIds, key)
	if err != nil {
		return nil, err
	}
	dataBytes, err := json.Marshal(users)
	if err != nil {
		global.Logger.Error("GetUserByIDs", zap.Error(err))
		return nil, err
	}
	err = json.Unmarshal(dataBytes, &commenters)
	if len(commenters) > 0 {
		for _, commenter := range commenters {
			mappedCommenters[commenter.ID.String()] = *commenter
		}
	}

	return mappedCommenters, nil
}

func (r *commentRepository) ListCommentsByPostIDWithCursor(ctx context.Context, postID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	var (
		wg                sync.WaitGroup
		comments          []model.Comment
		commentReplies    []model.CommentReply
		totalCommentCount int64
		err               error
		cursorDb          *mongo.Cursor
		start             int
		end               int
		totalComments     int64
	)

	filterComments := bson.M{
		"$or": []bson.M{
			{
				"post_id":           postID,
				"parent_comment_id": bson.M{"$exists": false},
			},
			{
				"$and": []bson.M{
					{"post_id": postID, "parent_comment_id": bson.M{"$exists": true}},
					{"reply_to_comment_id": bson.M{"$exists": false}},
				},
			},
		},
	}

	// Decode cursor if present
	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}

	fromCommentID := ctx.Value("from_comment_id").(string)
	numberOfStart := ctx.Value("number_of_start").(string)
	numberOfEnd := ctx.Value("number_of_end").(string)

	if numberOfStart != "" {
		parseToIn64, _ := utils.StringToInt64(numberOfStart)
		start = int(parseToIn64)
	}

	if numberOfEnd != "" {
		parseToIn64, _ := utils.StringToInt64(numberOfEnd)
		end = int(parseToIn64)
	}

	req := &model.ListCommentsByPostIDWithCursorRequest{
		NumberOfStart: &start,
		NumberOfEnd:   &end,
	}

	if fromCommentID != "" {
		req.FromCommentID = &fromCommentID
	}

	if req.FromCommentID != nil {
		comments, err = r.RangeCommentsFromCommentID(ctx, *req.FromCommentID, filterComments, int64(*req.NumberOfStart), int64(*req.NumberOfEnd))
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments: %w", err)
		}
		totalCommentCount = int64(len(comments))
	} else {
		filter := pagination.BuildCursorFilter(cursorInfo, filterComments)

		opts := options.Find().
			SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).
			SetLimit(int64(limit + 1))

		wg.Add(2)
		go func() {
			defer wg.Done()
			cursorDb, err = r.db.Collection(commentCollection).Find(ctx, bson.M{"$and": []bson.M{
				filter,
				bson.M{"post_id": postID},
			}}, opts)
			if err != nil {
				return
			}
			defer cursorDb.Close(ctx)

			if err = cursorDb.All(ctx, &comments); err != nil {
				return
			}
		}()
		go func() {
			defer wg.Done()
			totalCommentCount, err = r.db.Collection(commentCollection).CountDocuments(ctx, bson.M{
				"post_id":           postID,
				"parent_comment_id": bson.M{"$exists": false},
			})
			if err != nil {
				return
			}
		}()
		wg.Wait()
	}

	fmt.Println(filterComments)

	hasNext := len(comments) > limit
	if hasNext {
		comments = comments[:limit]
	}

	countsByParent := make(map[bson.ObjectID]int64)
	repliesByParent := make(map[bson.ObjectID][]model.RepliedComment)
	likedMap := make(map[bson.ObjectID]bool)
	mappedCommenters := make(map[string]model.AuthorBaseInfoDto)

	if len(comments) > 0 {
		wg.Add(4)
		go func() {
			defer wg.Done()
			countsByParent, err = r.CountChildOfComments(ctx, comments)
			if err != nil {
				return
			}
		}()
		go func() {
			defer wg.Done()
			repliesByParent, err = r.ListRepliesByCommentIDs(ctx, userID, comments)
			if err != nil {
				return
			}
		}()
		go func() {
			defer wg.Done()
			likedMap, err = r.MappedIsLikedComments(ctx, userID, comments)
			if err != nil {
				return
			}
		}()
		go func() {
			defer wg.Done()
			mappedCommenters, err = r.MappedCommentersByComments(ctx, comments, key)
			if err != nil {
				return
			}
		}()
		wg.Wait()

		if err != nil {
			return nil, err
		}
	}

	for _, comment := range comments {
		replies := repliesByParent[comment.ID]
		childCount := countsByParent[comment.ID]

		commentReply := model.CommentReply{
			ID:              comment.ID,
			PostID:          comment.PostID,
			CommenterID:     comment.CommenterID,
			Content:         comment.Content,
			Likes:           comment.Likes,
			Replies:         childCount,
			RepliedComments: replies,
			CreatedAt:       comment.CreatedAt,
			UpdatedAt:       comment.UpdatedAt,
			Liked:           likedMap[comment.ID],
		}

		if commenter, ok := mappedCommenters[comment.CommenterID]; ok {
			commentReply.Commenter = commenter
		}

		if comment.TimePin != nil && !comment.TimePin.IsZero() {
			commentReply.TimePin = comment.TimePin
		}
		if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
			commentReply.ParentCommentID = comment.ParentCommentID
		}

		commentReplies = append(commentReplies, commentReply)
	}

	commentReplyIds := make([]bson.ObjectID, 0, len(commentReplies))
	for _, commentReply := range commentReplies {
		commentReplyIds = append(commentReplyIds, commentReply.ID)
	}

	var userNotifications []model.UserNotification

	userNotificationsCursor, err := r.db.Collection(userNotificationsCollection).Find(ctx, bson.M{
		"notification_id": bson.M{"$in": commentReplyIds},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch start comments: %w", err)
	}
	defer userNotificationsCursor.Close(ctx)
	if err = userNotificationsCursor.All(ctx, &userNotifications); err != nil {
		return nil, fmt.Errorf("failed to decode start comments: %w", err)
	}

	mappedUserNotifications := make(map[bson.ObjectID]model.UserNotification)
	for _, userNotification := range userNotifications {
		mappedUserNotifications[userNotification.NotificationID] = userNotification
	}

	// Sort comments has time_pin and time_pin is not nil
	for i := range commentReplies {
		isRead := mappedUserNotifications[commentReplies[i].ID].Status == model.NotificationStatusRead
		commentReplies[i].IsRead = &isRead

		if commenter, ok := mappedCommenters[commentReplies[i].CommenterID]; ok {
			commentReplies[i].Commenter = commenter
			if commentReplies[i].RepliedComments != nil {
				for j, rc := range commentReplies[i].RepliedComments {
					if commentReplies[i].RepliedComments[j].Likes > 0 {
						isLiked, _ := r.IsCommentLiked(ctx, commentReplies[i].RepliedComments[j].ID, commentReplies[i].RepliedComments[j].CommenterID)
						commentReplies[i].RepliedComments[j].Liked = isLiked
					}
					if rcCommenter, rcOk := mappedCommenters[rc.CommenterID]; rcOk {
						commentReplies[i].RepliedComments[j].Commenter = rcCommenter
						replyToComment := commentReplies[i].RepliedComments[j].ReplyToComment
						if rtcCommenter, rtcOk := mappedCommenters[replyToComment.CommenterID]; rtcOk {
							commentReplies[i].RepliedComments[j].ReplyToComment.Commenter = rtcCommenter
						}
					}
				}
			}
		}

		sort.Slice(commentReplies, func(i, j int) bool {
			if commentReplies[i].TimePin != nil && commentReplies[j].TimePin != nil {
				return commentReplies[i].TimePin.Before(*commentReplies[j].TimePin)
			} else if commentReplies[i].TimePin != nil {
				return true
			} else if commentReplies[j].TimePin != nil {
				return false
			}
			return commentReplies[i].CreatedAt.After(commentReplies[j].CreatedAt)
		})
	}

	var nextCursor string
	if hasNext && len(commentReplies) > 0 {
		lastComment := commentReplies[len(commentReplies)-1]
		cursorInfo := pagination.CursorInfo{
			ID:        lastComment.ID,
			CreatedAt: lastComment.CreatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	totalComments = totalCommentCount
	_ = post.PostCacheService().GetCachedTotalComments(ctx, postID.Hex(), &totalComments)

	return &model.CommentCursorResponse{
		Comments:      commentReplies,
		TotalCount:    totalCommentCount,
		TotalComments: &totalComments,
		HasNext:       hasNext,
		NextCursor:    nextCursor,
	}, nil
}

func (r *commentRepository) LikeComment(ctx context.Context, commentLike *model.CommentLike) (*model.Comment, error) {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return &model.Comment{}, err
	}
	defer session.EndSession(ctx)

	count, err := r.db.Collection(commentLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"$and": []bson.M{
				bson.M{"comment_id": commentLike.CommentID},
				bson.M{"user_id": commentLike.UserID},
			},
		},
	)
	if err != nil {
		return &model.Comment{}, err
	}

	if count > 0 {
		return nil, fmt.Errorf("comment is liked")
	}

	commentLike.CreatedAt = time.Now()
	_, err = r.db.Collection(commentLikeCollection).InsertOne(ctx, commentLike)
	if err != nil {
		return &model.Comment{}, nil
	}

	comment, err := r.GetCommentByID(ctx, commentLike.CommentID)
	if err != nil {
		return &model.Comment{}, err
	}

	_, err = r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": commentLike.CommentID},
		bson.M{"$inc": bson.M{"likes": 1}},
	)
	if err != nil {
		return &model.Comment{}, err
	}

	return comment, nil
}

func (r *commentRepository) UnlikeComment(ctx context.Context, commentID bson.ObjectID, userID string) (*model.Comment, error) {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return &model.Comment{}, err
	}
	defer session.EndSession(ctx)

	result, err := r.db.Collection(commentLikeCollection).DeleteOne(
		ctx,
		bson.M{
			"comment_id": commentID,
			"user_id":    userID,
		},
	)
	if err != nil {
		return &model.Comment{}, err
	}

	if result.DeletedCount > 0 {
		_, err = r.db.Collection(commentCollection).UpdateOne(
			ctx,
			bson.M{"_id": commentID},
			bson.M{"$inc": bson.M{"likes": -1}},
		)
		if err != nil {
			return &model.Comment{}, err
		}
	}
	comment, err := r.GetCommentByID(ctx, commentID)

	if err != nil {
		return &model.Comment{}, err
	}

	return comment, err
}

func (r *commentRepository) IsCommentLiked(ctx context.Context, commentID bson.ObjectID, userID string) (bool, error) {
	count, err := r.db.Collection(commentLikeCollection).CountDocuments(
		ctx,
		bson.M{
			"comment_id": commentID,
			"user_id":    userID,
		},
	)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *commentRepository) GetCommentLikes(ctx context.Context, commentID bson.ObjectID) (int64, error) {
	count, err := r.db.Collection(commentLikeCollection).CountDocuments(
		ctx,
		bson.M{"comment_id": commentID},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *commentRepository) ListRepliesByCommentID(ctx context.Context, parentID bson.ObjectID, page, pageSize int) ([]*model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	skip := (page - 1) * pageSize

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize))

	filter := bson.M{"parent_comment_id": parentID}
	cursor, err := r.db.Collection(commentCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var replies []*model.Comment
	if err = cursor.All(ctx, &replies); err != nil {
		return nil, 0, err
	}

	count, err := r.db.Collection(commentCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return replies, count, nil
}

func (r *commentRepository) PinComment(ctx context.Context, commentID bson.ObjectID, userID string) (*time.Time, error) {
	timePin := time.Now()
	_, err := r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": commentID},
		bson.M{
			"$set": bson.M{
				"time_pin":   timePin,
				"updated_by": userID,
				"updated_at": timePin,
			},
		},
	)
	if err != nil {
		return nil, err
	}
	return &timePin, nil
}

func (r *commentRepository) UnpinComment(ctx context.Context, commentID bson.ObjectID, userID string) error {
	_, err := r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": commentID},
		bson.M{
			"$unset": bson.M{
				"time_pin": "",
			},
			"$set": bson.M{
				"updated_at": time.Now(),
				"updated_by": userID,
			},
		},
	)
	return err
}

func (r *commentRepository) GetPinnedCommentByPostID(ctx context.Context, postID bson.ObjectID) (*model.CommentReply, error) {
	var comment model.Comment
	filter := bson.M{
		"post_id":  postID,
		"time_pin": bson.M{"$gt": time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)},
	}

	err := r.db.Collection(commentCollection).FindOne(ctx, filter).Decode(&comment)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	var timePin *time.Time
	if comment.TimePin == nil || comment.TimePin.IsZero() {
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
		Liked:       false,
	}, nil
}

// ListCommentsByIDsWithCursor returns details for the given IDs and their direct replies (reply_to_comment_id missing)
func (r *commentRepository) ListCommentsByIDsWithCursor(ctx context.Context, ids []bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	var (
		wg                    sync.WaitGroup
		comments              []model.Comment
		totalCount            int64
		err                   error
		cursorDb              *mongo.Cursor
		mappedCommenters      = make(map[string]model.AuthorBaseInfoDto)
		replyToComments       []model.Comment
		replyToCommentIds     []bson.ObjectID
		likedMap              = make(map[bson.ObjectID]bool)
		mappedReplyToComments = make(map[bson.ObjectID]model.Comment)
		replyCommenterIds     []string
	)

	baseFilter := bson.M{"$or": []bson.M{
		{"parent_comment_id": bson.M{"$in": ids}},
		{"reply_to_comment_id": bson.M{"$in": ids}},
	}}

	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	filter := pagination.BuildCursorFilter(cursorInfo, baseFilter)

	opts := options.Find().SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).SetLimit(int64(limit + 1))

	cursorDb, err = r.db.Collection(commentCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursorDb.Close(ctx)

	if err = cursorDb.All(ctx, &comments); err != nil {
		return nil, err
	}

	hasNext := len(comments) > limit
	if hasNext {
		comments = comments[:limit]
	}

	commentIDs := make([]bson.ObjectID, 0, len(comments))
	commenterIds := make([]string, 0)
	seenCommenter := make(map[string]bool)
	commentReplies := make([]model.CommentReply, 0, len(comments))

	for _, c := range comments {
		commentIDs = append(commentIDs, c.ID)
		if c.CommenterID != "" && !seenCommenter[c.CommenterID] {
			seenCommenter[c.CommenterID] = true
			commenterIds = append(commenterIds, c.CommenterID)
		}
		if c.ReplyToCommentID != nil && !c.ReplyToCommentID.IsZero() {
			replyToCommentIds = append(replyToCommentIds, *c.ReplyToCommentID)
		}
	}

	if len(comments) > 0 {
		wg.Add(4)
		go func() {
			defer wg.Done()
			likedMap, err = r.MappedIsLikedComments(ctx, userID, comments)
			if err != nil {
				return
			}
		}()
		go func() {
			defer wg.Done()
			mappedCommenters, err = r.MappedCommentersByComments(ctx, comments, key)
			if err != nil {
				return
			}
		}()
		go func() {
			wg.Done()
			totalCount, err = r.db.Collection(commentCollection).CountDocuments(ctx, baseFilter)
			if err != nil {
				return
			}
		}()
		go func() {
			wg.Done()
			replyToCommentsCursor, err := r.db.Collection(commentCollection).Find(ctx, bson.M{
				"_id": bson.M{"$in": replyToCommentIds},
			})
			if err != nil {
				return
			}
			defer replyToCommentsCursor.Close(ctx)
			if err = replyToCommentsCursor.All(ctx, &replyToComments); err != nil {
				return
			}
		}()
		wg.Wait()

		if err != nil {
			return nil, err
		}
	}

	for _, replyToComment := range replyToComments {
		mappedReplyToComments[replyToComment.ID] = replyToComment
		if _, ok := mappedCommenters[replyToComment.CommenterID]; !ok {
			replyCommenterIds = append(replyCommenterIds, replyToComment.CommenterID)
		}
	}

	if len(replyCommenterIds) > 0 {
		replyCommenters, err := r.MappedCommentersByComments(ctx, replyToComments, key)
		if err != nil {
			return nil, err
		}
		for _, replyCommenter := range replyCommenters {
			if _, ok := mappedCommenters[replyCommenter.ID.String()]; !ok {
				mappedCommenters[replyCommenter.ID.String()] = replyCommenter
			}
		}
	}

	for _, c := range comments {
		cr := model.CommentReply{
			ID:          c.ID,
			PostID:      c.PostID,
			CommenterID: c.CommenterID,
			Content:     c.Content,
			Likes:       c.Likes,
			CreatedAt:   c.CreatedAt,
			UpdatedAt:   c.UpdatedAt,
			Liked:       likedMap[c.ID],
			Commenter:   mappedCommenters[c.CommenterID],
		}
		if c.ParentCommentID != nil && !c.ParentCommentID.IsZero() {
			cr.ParentCommentID = c.ParentCommentID
		}
		if c.ReplyToCommentID != nil && !c.ReplyToCommentID.IsZero() {
			replyToComment := mappedReplyToComments[*c.ReplyToCommentID]
			if !replyToComment.ID.IsZero() {
				cr.ReplyToCommentID = c.ReplyToCommentID
				cr.ReplyToComment = &model.ReplyToComment{
					ID:               replyToComment.ID,
					PostID:           replyToComment.PostID,
					CommenterID:      replyToComment.CommenterID,
					Content:          replyToComment.Content,
					Likes:            replyToComment.Likes,
					ParentCommentID:  replyToComment.ParentCommentID,
					ReplyToCommentID: replyToComment.ReplyToCommentID,
					TimePin:          replyToComment.TimePin,
					CreatedAt:        replyToComment.CreatedAt,
					UpdatedAt:        replyToComment.UpdatedAt,
				}
				repliedUser := mappedCommenters[replyToComment.CommenterID]
				if err == nil {
					cr.ReplyToComment.Commenter = model.AuthorBaseInfoDto{
						ID:        repliedUser.ID,
						Email:     repliedUser.Email,
						FirstName: repliedUser.FirstName,
						LastName:  repliedUser.LastName,
						Avatar:    repliedUser.Avatar,
					}
				}
			}
		}
		if c.TimePin != nil && !c.TimePin.IsZero() {
			cr.TimePin = c.TimePin
		}
		commentReplies = append(commentReplies, cr)
	}

	var nextCursor string
	if hasNext && len(commentReplies) > 0 {
		last := commentReplies[len(commentReplies)-1]
		next, _ := pagination.EncodeCursor(pagination.CursorInfo{ID: last.ID, CreatedAt: last.CreatedAt})
		nextCursor = next
	}

	return &model.CommentCursorResponse{Comments: commentReplies, TotalCount: totalCount, HasNext: hasNext, NextCursor: nextCursor}, nil
}

// ListRepliesByParentAndReplyToWithCursor returns replies under a parent and a specific reply_to_comment_id
func (r *commentRepository) ListRepliesByParentAndReplyToWithCursor(ctx context.Context, parentID bson.ObjectID, replyToID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	var (
		commenters       []model.AuthorBaseInfoDto
		mappedCommenters = make(map[string]model.AuthorBaseInfoDto)
	)
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	baseFilter := bson.M{
		"parent_comment_id":   parentID,
		"reply_to_comment_id": replyToID,
	}
	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	filter := pagination.BuildCursorFilter(cursorInfo, baseFilter)
	opts := options.Find().SetSort(bson.D{{"updated_at", -1}, {"_id", -1}}).SetLimit(int64(limit + 1))

	cur, err := r.db.Collection(commentCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var docs []*model.Comment
	if err = cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	hasNext := len(docs) > limit
	if hasNext {
		docs = docs[:limit]
	}

	ids := make([]bson.ObjectID, 0, len(docs))
	commenterIds := make([]string, 0)
	for _, d := range docs {
		ids = append(ids, d.ID)
		commenterIds = append(commenterIds, d.CommenterID)
	}

	if len(commenterIds) > 0 {
		users, err := user.UserService().ListUserByIds(ctx, commenterIds, key)
		if err != nil {
			return nil, err
		}
		dataBytes, err := json.Marshal(users)
		if err != nil {
			global.Logger.Error("GetUserByIDs", zap.Error(err))
			return nil, err
		}
		err = json.Unmarshal(dataBytes, &commenters)

		for _, commenter := range commenters {
			mappedCommenters[commenter.ID.String()] = commenter
		}
	}

	liked := make(map[bson.ObjectID]bool)
	if userID != "" && len(ids) > 0 {
		type likeDoc struct {
			CommentID bson.ObjectID `bson:"comment_id"`
		}
		lcur, lerr := r.db.Collection(commentLikeCollection).Find(ctx, bson.M{"user_id": userID, "comment_id": bson.M{"$in": ids}}, options.Find().SetProjection(bson.M{"comment_id": 1}))
		if lerr == nil {
			defer lcur.Close(ctx)
			for lcur.Next(ctx) {
				var ld likeDoc
				if err = lcur.Decode(&ld); err != nil {
					return nil, err
				}
				liked[ld.CommentID] = true
			}
			if err = lcur.Err(); err != nil {
				return nil, err
			}
		}
	}

	res := make([]model.CommentReply, 0, len(docs))
	for _, c := range docs {
		cr := model.CommentReply{
			ID:               c.ID,
			PostID:           c.PostID,
			CommenterID:      c.CommenterID,
			Content:          c.Content,
			Likes:            c.Likes,
			Commenter:        mappedCommenters[c.CommenterID],
			ParentCommentID:  &parentID,
			ReplyToCommentID: &replyToID,
			CreatedAt:        c.CreatedAt,
			UpdatedAt:        c.UpdatedAt,
			Liked:            liked[c.ID],
		}
		if cr.TimePin != nil && !c.TimePin.IsZero() {
			cr.TimePin = c.TimePin
		}
		res = append(res, cr)
	}

	total, err := r.db.Collection(commentCollection).CountDocuments(ctx, baseFilter)
	if err != nil {
		return nil, err
	}

	var nextCursor string
	if hasNext && len(res) > 0 {
		last := res[len(res)-1]
		next, _ := pagination.EncodeCursor(pagination.CursorInfo{ID: last.ID, CreatedAt: last.CreatedAt})
		nextCursor = next
	}

	return &model.CommentCursorResponse{Comments: res, TotalCount: total, HasNext: hasNext, NextCursor: nextCursor}, nil
}
