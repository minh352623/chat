package repo

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/user"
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
	GetRepliedCommentByCommentID(ctx context.Context, id bson.ObjectID, userID string) (*model.CommentReply, error)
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
	PinComment(ctx context.Context, commentID bson.ObjectID) (*time.Time, error)
	UnpinComment(ctx context.Context, commentID bson.ObjectID) error
	GetPinnedCommentByPostID(ctx context.Context, postID bson.ObjectID) (*model.CommentReply, error)
}

type commentRepository struct {
	db *mongo.Database
}

func (r *commentRepository) GetRepliedCommentByCommentID(ctx context.Context, id bson.ObjectID, userID string) (*model.CommentReply, error) {
	//TODO implement me
	panic("implement me")
}

func NewCommentRepo(db *mongo.Database) ICommentRepository {
	return &commentRepository{
		db: db,
	}
}

func (r *commentRepository) CreateComment(ctx context.Context, comment *model.Comment) error {
	if comment.ID.IsZero() {
		comment.ID = bson.NewObjectID()
	}
	comment.Likes = 0

	_, err := r.db.Collection(commentCollection).InsertOne(ctx, comment)
	return err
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

func (r *commentRepository) ListCommentsByPostIDWithCursor(ctx context.Context, postID bson.ObjectID, cursor string, limit int, userID string, key string) (*model.CommentCursorResponse, error) {
	limit = pagination.GetDefaultLimit(limit, 50, 50)
	var (
		wg                sync.WaitGroup
		comments          []model.Comment
		commentReplies    []model.CommentReply
		commenterIds      []string
		commenters        []*model.AuthorBaseInfoDto
		totalCommentCount int64
		err               error
		cursorDb          *mongo.Cursor
	)

	filterComments := bson.M{"$or": []bson.M{
		bson.M{
			"post_id": postID, "parent_comment_id": bson.M{"$exists": false}},
		bson.M{"$and": []bson.M{
			bson.M{"post_id": postID, "parent_comment_id": bson.M{"$exists": true}},
			bson.M{"post_id": postID, "reply_to_comment_id": bson.M{"$exists": false}},
		}},
	}}

	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}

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

	if err = cursorDb.All(ctx, &comments); err != nil {
		return nil, err
	}

	hasNext := len(comments) > limit
	if hasNext {
		comments = comments[:limit]
	}

	mappedCommenterIds := make(map[string]bool)

	commentIDs := make([]bson.ObjectID, 0, len(comments))
	for _, comment := range comments {
		if !mappedCommenterIds[comment.CommenterID] {
			mappedCommenterIds[comment.CommenterID] = true
			commenterIds = append(commenterIds, comment.CommenterID)
		}
		commentIDs = append(commentIDs, comment.ID)
	}

	type countRes struct {
		ID    bson.ObjectID `bson:"_id"`
		Count int64         `bson:"count"`
	}
	countsByParent := make(map[bson.ObjectID]int64)
	if len(commentIDs) > 0 {
		pipeline := mongo.Pipeline{
			bson.D{{Key: "$match", Value: bson.M{
				"parent_comment_id": bson.M{"$in": commentIDs},
				//"reply_to_comment_id": bson.M{"$exists": false},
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
			if err = aggCur.Decode(&res); err != nil {
				return nil, err
			}
			countsByParent[res.ID] = res.Count
		}
		if err = aggCur.Err(); err != nil {
			return nil, err
		}
	}

	repliesByParent := make(map[bson.ObjectID][]model.RepliedComment)
	if len(commentIDs) > 0 {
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
		if err = rcur.All(ctx, &allReplied); err != nil {
			return nil, err
		}

		repliedIDs := make([]bson.ObjectID, 0, len(allReplied))
		replyToIDs := make([]bson.ObjectID, 0, len(allReplied))
		replyToIDSeen := make(map[bson.ObjectID]bool)
		for _, rc := range allReplied {
			repliedIDs = append(repliedIDs, rc.ID)
			if !rc.ReplyToCommentID.IsZero() && !replyToIDSeen[*rc.ReplyToCommentID] {
				replyToIDSeen[*rc.ReplyToCommentID] = true
				replyToIDs = append(replyToIDs, *rc.ReplyToCommentID)
			}
		}

		countsByReplyTo := make(map[bson.ObjectID]int64)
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
				if err = aggCur2.Decode(&res); err != nil {
					return nil, err
				}
				countsByReplyTo[res.ID] = res.Count
			}
			if err = aggCur2.Err(); err != nil {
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
				if err = rtCur.Decode(&cm); err != nil {
					return nil, err
				}
				replyToMap[cm.ID] = cm
				if cm.CommenterID != "" && !mappedCommenterIds[cm.CommenterID] {
					mappedCommenterIds[cm.CommenterID] = true
					commenterIds = append(commenterIds, cm.CommenterID)
				}
			}
			if err = rtCur.Err(); err != nil {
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
	}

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

		if comment.TimePin != nil && !comment.TimePin.IsZero() {
			commentReply.TimePin = comment.TimePin
		}
		if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
			commentReply.ParentCommentID = comment.ParentCommentID
		}
		commentReplies = append(commentReplies, commentReply)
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
	}

	mappedCommenters := make(map[string]model.AuthorBaseInfoDto)
	if len(commenters) > 0 {
		for _, commenter := range commenters {
			mappedCommenters[commenter.ID.String()] = *commenter
		}

		// Sort comments has time_pin and time_pin is not nil
		for i := range commentReplies {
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

	return &model.CommentCursorResponse{
		Comments:   commentReplies,
		TotalCount: totalCommentCount,
		HasNext:    hasNext,
		NextCursor: nextCursor,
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

func (r *commentRepository) PinComment(ctx context.Context, commentID bson.ObjectID) (*time.Time, error) {
	timePin := time.Now()
	_, err := r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": commentID},
		bson.M{
			"$set": bson.M{
				"time_pin":   timePin,
				"updated_at": timePin,
			},
		},
	)
	if err != nil {
		return nil, err
	}
	return &timePin, nil
}

func (r *commentRepository) UnpinComment(ctx context.Context, commentID bson.ObjectID) error {
	_, err := r.db.Collection(commentCollection).UpdateOne(
		ctx,
		bson.M{"_id": commentID},
		bson.M{
			"$unset": bson.M{
				"time_pin": "",
			},
			"$set": bson.M{
				"updated_at": time.Now(),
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
		comments         []*model.Comment
		totalCount       int64
		err              error
		cursorDb         *mongo.Cursor
		commenters       []model.AuthorBaseInfoDto
		mappedCommenters = make(map[string]model.AuthorBaseInfoDto)
	)

	baseFilter := bson.M{"$or": []bson.M{
		//{`_id`: bson.M{"$in": ids}},
		//{"parent_comment_id": bson.M{"$in": ids}, "reply_to_comment_id": bson.M{"$exists": false}},
		{"parent_comment_id": bson.M{"$in": ids}},
		{"reply_to_comment_id": bson.M{"$in": ids}},
	}}

	cursorInfo, err := pagination.DecodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	filter := pagination.BuildCursorFilter(cursorInfo, baseFilter)
	fmt.Println(filter)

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
	for _, c := range comments {
		commentIDs = append(commentIDs, c.ID)
		if c.CommenterID != "" && !seenCommenter[c.CommenterID] {
			seenCommenter[c.CommenterID] = true
			commenterIds = append(commenterIds, c.CommenterID)
		}
	}

	likedMap := make(map[bson.ObjectID]bool)
	if userID != "" && len(commentIDs) > 0 {
		type likeDoc struct {
			CommentID bson.ObjectID `bson:"comment_id"`
		}
		lcur, lerr := r.db.Collection(commentLikeCollection).Find(ctx, bson.M{"user_id": userID, "comment_id": bson.M{"$in": commentIDs}}, options.Find().SetProjection(bson.M{"comment_id": 1}))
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

	totalCount, err = r.db.Collection(commentCollection).CountDocuments(ctx, baseFilter)
	if err != nil {
		return nil, err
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

	commentReplies := make([]model.CommentReply, 0, len(comments))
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
			var replyToComment model.Comment
			err := r.db.Collection(commentCollection).FindOne(ctx, bson.M{"_id": c.ReplyToCommentID}).Decode(&replyToComment)
			if err == nil && !replyToComment.ID.IsZero() {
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
				repliedUser, err := user.UserService().GetUserByID(ctx, replyToComment.CommenterID, key)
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
