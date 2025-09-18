package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/comment"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	consts "ecom/pkg/const"
	"fmt"
	"slices"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type commentNotificationImpl struct {
	commentRepo repo.ICommentRepository
	postRepo    repo.IPostRepository
}

func NewCommentNotificationImpl(commentRepo repo.ICommentRepository, postRepo repo.IPostRepository) comment.ICommentNotificationService {
	return &commentNotificationImpl{
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}

func (c *commentNotificationImpl) SendCommentNotifications(ctx context.Context, comment *model.CommentReply, post *model.Post) error {
	global.Logger.Info("Sending comment notifications", zap.String("comment_id", comment.ID.Hex()), zap.String("post_id", post.ID.Hex()))

	// Get all participants (post author + all commenters except current commenter)
	participants, err := c.GetPostParticipants(ctx, post.ID.Hex())
	if err != nil {
		global.Logger.Error("Failed to get post participants", zap.Error(err))
		return err
	}

	// Remove the current commenter from notification recipients
	filteredParticipants := make([]string, 0)
	for _, participant := range participants {
		if participant != comment.CommenterID {
			filteredParticipants = append(filteredParticipants, participant)
		}
	}

	if len(filteredParticipants) == 0 {
		global.Logger.Info("No participants to notify")
		return nil
	}

	// Get online users to determine delivery method
	dataOnline, errOnline := notification.NotificationHandler().GetListUserOnline(ctx, "online:index", false)
	if errOnline != nil {
		global.Logger.Error("Failed to get online users", zap.Error(errOnline))
		return errOnline
	}

	// Process notifications in batches
	batchSize := 100
	totalParticipants := len(filteredParticipants)
	totalBatches := (totalParticipants + batchSize - 1) / batchSize

	var wg sync.WaitGroup

	for batch := range totalBatches {
		batchParticipants := filteredParticipants[batch*batchSize : min((batch+1)*batchSize, totalParticipants)]

		wg.Add(len(batchParticipants))
		for _, participant := range batchParticipants {
			go func(p string) {
				defer wg.Done()
				c.sendNotificationToParticipant(ctx, comment, post, p, dataOnline.Users)
			}(participant)
		}
		wg.Wait()
	}

	global.Logger.Info("Comment notifications sent successfully", zap.Int("recipients", len(filteredParticipants)))
	return nil
}

func (c *commentNotificationImpl) sendNotificationToParticipant(ctx context.Context, comment *model.CommentReply, post *model.Post, participantID string, onlineUsers []string) {
	// Build notification payload
	notificationPayload := c.BuildCommentNotificationPayload(comment, post, participantID)

	// Determine if user is online and send appropriate notification
	if slices.Contains(onlineUsers, participantID) {
		// User is online - send real-time WebSocket notification
		err := notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
			"channel": "user:" + participantID,
			"data": map[string]interface{}{
				"transaction_type": consts.TransactionTypeCommentNotification,
				"detail":           comment,
				"post_id":          post.ID.Hex(),
				"post_title":       post.Title,
				"message":          fmt.Sprintf("New comment on \"%s\"", post.Title),
				"success":          true,
			},
		})
		if err != nil {
			global.Logger.Error("Failed to send WebSocket notification",
				zap.Error(err),
				zap.String("participant_id", participantID),
				zap.String("comment_id", comment.ID.Hex()))
		}
	} else {
		// User is offline - send push notification
		err := notification.NotificationHandler().SendNotification(notificationPayload)
		if err != nil {
			global.Logger.Error("Failed to send push notification",
				zap.Error(err),
				zap.String("participant_id", participantID),
				zap.String("comment_id", comment.ID.Hex()))
		}
	}
}

func (c *commentNotificationImpl) GetPostParticipants(ctx context.Context, postID string) ([]string, error) {
	// Convert postID to ObjectID
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, fmt.Errorf("invalid post ID: %w", err)
	}

	// Get post details to get the author
	post, err := c.postRepo.GetPostByID(ctx, postObjectID, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	// Get all unique commenter IDs for this post
	commenters, err := c.getUniqueCommenters(ctx, postObjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get commenters: %w", err)
	}

	// Combine post author and commenters
	participants := make([]string, 0)
	participantSet := make(map[string]bool)

	// Add post author
	if post.OwnerID != "" && !participantSet[post.OwnerID] {
		participants = append(participants, post.OwnerID)
		participantSet[post.OwnerID] = true
	}

	// Add all commenters
	for _, commenter := range commenters {
		if !participantSet[commenter] {
			participants = append(participants, commenter)
			participantSet[commenter] = true
		}
	}

	return participants, nil
}

func (c *commentNotificationImpl) getUniqueCommenters(ctx context.Context, postID bson.ObjectID) ([]string, error) {
	// Use MongoDB aggregation to get unique commenter_ids
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"post_id": postID,
			},
		},
		{
			"$group": bson.M{
				"_id": "$commenter_id",
			},
		},
		{
			"$project": bson.M{
				"_id":          0,
				"commenter_id": "$_id",
			},
		},
	}

	cursor, err := global.MongoDB.Database(global.Config.MongoDB.DBName).Collection("comments").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		CommenterID string `bson:"commenter_id"`
	}

	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	commenters := make([]string, len(results))
	for i, result := range results {
		commenters[i] = result.CommenterID
	}

	return commenters, nil
}

func (c *commentNotificationImpl) BuildCommentNotificationPayload(comment *model.CommentReply, post *model.Post, recipientID string) types.NotificationData {
	// Determine notification type based on comment type
	var eventName string
	var title string
	var message string

	if comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero() {
		// This is a reply to a comment
		eventName = "comment_reply"
		title = "New Reply"
		if comment.ReplyToCommentID != nil && !comment.ReplyToCommentID.IsZero() {
			message = "Someone replied to your comment"
		} else {
			message = "New reply on a post you're following"
		}
	} else {
		// This is a top-level comment
		eventName = "new_comment"
		title = "New Comment"
		message = fmt.Sprintf("New comment on \"%s\"", post.Title)
	}

	return types.NotificationData{
		ChannelName: recipientID,
		EventName:   eventName,
		Title:       title,
		Message: types.SendNotificationMessage{
			Data: map[string]interface{}{
				"comment_id":   comment.ID.Hex(),
				"post_id":      post.ID.Hex(),
				"post_title":   post.Title,
				"commenter_id": comment.CommenterID,
				"content":      comment.Content,
				"is_reply":     comment.ParentCommentID != nil && !comment.ParentCommentID.IsZero(),
			},
			Message: message,
		},
	}
}
