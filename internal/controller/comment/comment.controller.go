package comment

import (
	"ecom/internal/model"
	"ecom/internal/service/comment"
	"ecom/internal/service/notification"
	"ecom/internal/service/post"
	"ecom/internal/service/user"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var Comment = new(CommentController)

type CommentController struct{}

func NewCommentController() *CommentController {
	return &CommentController{}
}

// MarkCommentNotificationAsRead marks specific comment notifications as read
// @Summary Mark comment notifications as read
// @Description Mark specific comment notifications as read for the authenticated user
// @Tags User - Comments
// @Accept json
// @Produce json
// @Param api_key query string true "Api key"
// @Param request body model.MarkNotificationsReadRequest true "Mark notifications read request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/notifications/read [post]
// @Security bearerToken
func (c *CommentController) MarkCommentNotificationAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req model.MarkNotificationsReadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	if len(req.NotificationIDs) == 0 {
		response.ErrorResponse(ctx, http.StatusBadRequest, "at least one notification ID is required")
		return
	}

	userData, err := user.UserService().GetUserByID(ctx, userInfo.Sub.String(), apiKey)

	if err != nil {
		response.ErrorResponse(ctx, http.StatusNotFound, fmt.Sprintf("user not found: %s", userInfo.Sub.String()))
		return
	}

	var (
		wg       sync.WaitGroup
		postItem *model.PostResponse
	)

	// Mark each notification as read
	for _, notificationID := range req.NotificationIDs {
		// Get the comment to verify it exists
		commentInfo, err := comment.CommentService().GetComment(ctx, notificationID, userInfo.Sub.String(), apiKey)
		if err != nil {
			response.ErrorResponse(ctx, http.StatusNotFound, fmt.Sprintf("comment not found: %s", notificationID))
			return
		}

		var numberOfRead *int64

		wg.Add(2)
		go func() {
			defer wg.Done()
			postItem, err = post.PostService().GetPostByID(ctx, commentInfo.PostID.Hex(), userData.ID.String(), apiKey)
			if err != nil {
			}
		}()
		go func() {
			defer wg.Done()
			numberOfRead, err = notification.NotificationService().MarkNotificationAsRead(ctx, userInfo.Sub.String(), notificationID)
			if err != nil {
			}
		}()
		wg.Wait()

		if err != nil {
			fmt.Println(err)
			response.ErrorResponse(ctx, http.StatusBadRequest, fmt.Sprintf("failed to mark notification as read: %s", notificationID))
			return
		}

		var (
			countUnreadMessage  int64
			oldestUnreadMessage string
			cachedData          map[string]interface{}
		)

		if postItem.Type == model.PostReelType {
			err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, commentInfo.PostID.Hex(), &cachedData, userData.ID.String())
		} else {
			err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, commentInfo.PostID.Hex(), &cachedData, userData.RoleID.String())
		}

		countUnreadMessage = int64(cachedData["total_unread_comment"].(float64))
		oldestUnreadMessage = cachedData["oldest_unread_comment"].(string)

		if countUnreadMessage == *numberOfRead {
			oldestUnreadMessage = ""
		}

		if postItem.Type == model.PostReelType {
			post.PostCacheService().CacheTotalUnreadComments(ctx, commentInfo.PostID.Hex(), map[string]interface{}{"total_unread_comment": countUnreadMessage - *numberOfRead, "oldest_unread_comment": oldestUnreadMessage}, userData.ID.String())
		} else {
			post.PostCacheService().CacheTotalUnreadComments(ctx, commentInfo.PostID.Hex(), map[string]interface{}{"total_unread_comment": countUnreadMessage - *numberOfRead, "oldest_unread_comment": oldestUnreadMessage}, userData.RoleID.String())
		}

	}

	response.SuccessResponse(ctx, http.StatusOK, "notifications marked as read")
}

// MarkAllCommentNotificationsAsRead marks all comment notifications as read
// @Summary Mark all comment notifications as read
// @Description Mark all unread comment notifications as read for the authenticated user
// @Tags User - Comments
// @Accept json
// @Produce json
// @Param api_key query string true "Api key"
// @Param id path string true "Mark as read for all comments after this comment"
// @Success 200 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id}/notifications/read-all [post]
// @Security bearerToken
func (c *CommentController) MarkAllCommentNotificationsAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	commentID := ctx.Param("id")
	if commentID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Id of comment is required")
		return
	}
	userData, err := user.UserService().GetUserByID(ctx, userInfo.Sub.String(), apiKey)

	if err != nil {
		response.ErrorResponse(ctx, http.StatusNotFound, fmt.Sprintf("user not found: %s", userInfo.Sub.String()))
		return
	}
	numberOfRead, err := notification.NotificationService().MarkAllCommentNotificationsAsRead(ctx, userInfo.Sub.String(), commentID, userData.Role.Slug)
	if err != nil {
		fmt.Println(err)
		response.SuccessResponse(ctx, http.StatusOK, "all comment notifications marked as read")
	}

	fmt.Println(*numberOfRead, "numberOfRead")

	commentInfo, err := comment.CommentService().GetComment(ctx, commentID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusNotFound, fmt.Sprintf("comment not found: %s", commentID))
		return
	}

	var rawPost model.PostResponse

	err = post.PostCacheService().GetCachedPost(ctx, commentInfo.PostID.Hex(), &rawPost)

	if err != nil {
		postItem, err := post.PostService().GetPostByID(ctx, commentInfo.PostID.Hex(), userInfo.Sub.String(), apiKey)
		if err == nil {
			rawPost = *postItem
			post.PostCacheService().CachePost(ctx, commentInfo.PostID.Hex(), &rawPost)
		}
	}

	var (
		countUnreadMessage  int64
		oldestUnreadMessage string
		cachedData          map[string]interface{}
	)

	if rawPost.Type == model.PostReelType {
		err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, commentInfo.PostID.Hex(), &cachedData, userData.ID.String())
	} else {
		err = post.PostCacheService().GetCachedTotalUnreadComments(ctx, commentInfo.PostID.Hex(), &cachedData, userData.RoleID.String())
	}

	if _, ok := cachedData["total_unread_comment"]; !ok {
		countUnreadMessage = *numberOfRead
	} else {
		countUnreadMessage = int64(cachedData["total_unread_comment"].(float64))
	}

	if _, ok := cachedData["oldest_unread_comment"]; !ok {
		oldestUnreadMessage = ""
	} else {
		oldestUnreadMessage = cachedData["oldest_unread_comment"].(string)
	}

	fmt.Println(oldestUnreadMessage, countUnreadMessage, "After read all", rawPost.Type)

	if *numberOfRead == countUnreadMessage {
		oldestUnreadMessage = ""
	}

	if rawPost.Type == model.PostReelType {
		post.PostCacheService().CacheTotalUnreadComments(ctx, commentInfo.PostID.Hex(), map[string]interface{}{"total_unread_comment": countUnreadMessage - *numberOfRead, "oldest_unread_comment": oldestUnreadMessage}, userData.ID.String())
	} else {
		post.PostCacheService().CacheTotalUnreadComments(ctx, commentInfo.PostID.Hex(), map[string]interface{}{"total_unread_comment": countUnreadMessage - *numberOfRead, "oldest_unread_comment": oldestUnreadMessage}, userData.RoleID.String())
	}

	response.SuccessResponse(ctx, http.StatusOK, "all comment notifications marked as read")
}

// CreateCommentWithTreeNodes godoc
// @Summary Create a new comment or reply
// @Description When parent_comment_id is provided, a reply will be created; otherwise a top-level comment on a post.
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateCommentRequest true "Comment creation request"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/tree-nodes [post]
func (c *CommentController) CreateCommentWithTreeNodes(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	var req model.CreateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	commentItem, err := comment.CommentService().CreateNewCommentTree(ctx, userInfo.Sub.String(), &req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, commentItem)
}

// CreateComment godoc
// @Summary Create a new comment or reply
// @Description When parent_comment_id is provided, a reply will be created; otherwise a top-level comment on a post.
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateCommentRequest true "Comment creation request"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments [post]
func (c *CommentController) CreateComment(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	var req model.CreateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	commentItem, err := comment.CommentService().CreateComment(ctx, userInfo.Sub.String(), &req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, commentItem)
}

// GetComment godoc
// @Summary Get a comment by ID
// @Description Get a comment by its ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id} [get]
func (c *CommentController) GetComment(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	commentID := ctx.Param("id")

	comment, err := comment.CommentService().GetComment(ctx, commentID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comment)
}

// UnpinComment godoc
// @Summary Unpin a comment
// @Description Unpin a comment by its ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id}/unpin-comment [post]
// @Param api_key query string true "Api key"
func (c *CommentController) UnpinComment(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	cmt, err := comment.CommentService().UnpinComment(ctx, commentID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, cmt)
}

// PinComment godoc
// @Summary Pin a comment
// @Description Pin a comment by its ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id}/pin-comment [post]
// @Param api_key query string true "Api key"
func (c *CommentController) PinComment(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	cmt, err := comment.CommentService().PinComment(ctx, commentID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, cmt)
}

// UpdateComment godoc
// @Summary Update a comment
// @Description Update a comment with the provided content
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Param request body model.UpdateCommentRequest true "Comment update request"
// @Success 200 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /comments/{id} [put]
func (c *CommentController) UpdateComment(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	var req model.UpdateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	commentInfo, err := comment.CommentService().UpdateComment(ctx, commentID, userInfo.Sub.String(), &req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, commentInfo)
}

// DeleteComment godoc
// @Summary Delete a comment
// @Description Delete a comment by its ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /comments/{id} [delete]
func (c *CommentController) DeleteComment(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	msg, err := comment.CommentService().DeleteComment(ctx, commentID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	err = post.PostCacheService().InvalidatePostCache(ctx, msg.PostID.Hex())
	if err != nil {
		return
	}
	err = post.PostCacheService().InvalidatePostCache(ctx, post.PostCacheService().GeneratePostCacheKey(msg.PostID.Hex(), "with-comments"))
	if err != nil {
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, msg)
}

// ListCommentsByPostID godoc
// @Summary List comments for a post
// @Description Get a paginated list of comments for a post
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 10)"
// @Success 200 {object} model.CommentListResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/post/{id} [get]
// @Param api_key query string true "Api key"
func (c *CommentController) ListCommentsByPostID(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	fmt.Println("Listing comments for post:", postID, "userID:", userInfo.Sub.String())
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	fmt.Println("Listing comments for post:", postID, "page:", page, "pageSize:", pageSize, "userID:", userInfo.Sub.String())

	comments, err := comment.CommentService().ListCommentsByPostID(ctx, postID, page, pageSize, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
}

// LikeComment godoc
// @Summary Like a comment or reply
// @Description Add a like to a comment or reply
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment or Reply ID"
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /comments/{id}/like [post]
func (c *CommentController) LikeComment(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	cmt, err := comment.CommentService().LikeComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, cmt)
}

// UnlikeComment godoc
// @Summary Unlike a comment or reply
// @Description Remove a like from a comment or reply
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment or Reply ID"
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /comments/{id}/unlike [post]
func (c *CommentController) UnlikeComment(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	cmt, err := comment.CommentService().UnlikeComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, cmt)
}

// GetPinnedCommentByPostID godoc
// @Summary Get pinned comment for a post
// @Description Get the pinned comment for a specific post by post ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.CommentReply
// @Success 200 {object} model.Comment
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/post/{id}/pinned [get]
// @Param api_key query string true "Api key"
func (c *CommentController) GetPinnedCommentByPostID(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	pinnedComment, err := comment.CommentService().GetPinnedCommentByPostID(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if pinnedComment == nil {
		response.SuccessResponse(ctx, http.StatusOK, nil)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, pinnedComment)
}

// GetCommentsByIDsWithCursor godoc
// @Summary Get comments by IDs and their direct child comments
// @Description Return detail comments and list comments with parent_comment_id in IDs and reply_to_comment_id is null
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param ids query []string true "List of comment IDs"
// @Param cursor query string false "Pagination cursor"
// @Param limit query int false "Limit (default: 50, max: 50)"
// @Success 200 {object} model.CommentCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/by-ids [get]
// @Param api_key query string true "Api key"
func (c *CommentController) GetCommentsByIDsWithCursor(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	ids := ctx.QueryArray("ids")
	cursor := ctx.DefaultQuery("cursor", "")
	limitStr := ctx.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)

	var parsedIds []bson.ObjectID

	for _, id := range ids {
		parsedID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			response.ErrorResponse(ctx, response.BadRequest, err.Error())
		}
		parsedIds = append(parsedIds, parsedID)
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	res, err := comment.CommentService().ListCommentsByIDsWithCursor(ctx, ids, cursor, limit, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetRepliesByParentAndReplyToWithCursor godoc
// @Summary Get replies by parent_comment_id and reply_to_comment_id
// @Description Return the list of replies filtered by parent_comment_id and reply_to_comment_id
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param parent_id query string true "Parent comment ID"
// @Param reply_to_id query string true "Reply to comment ID"
// @Param cursor query string false "Pagination cursor"
// @Param limit query int false "Limit (default: 50, max: 50)"
// @Success 200 {object} model.CommentCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/replies [get]
// @Param api_key query string true "Api key"
func (c *CommentController) GetRepliesByParentAndReplyToWithCursor(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	parentID := ctx.Query("parent_id")
	replyToID := ctx.Query("reply_to_id")
	cursor := ctx.DefaultQuery("cursor", "")
	limitStr := ctx.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	_, err = bson.ObjectIDFromHex(parentID)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	_, err = bson.ObjectIDFromHex(replyToID)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	res, err := comment.CommentService().ListRepliesByParentAndReplyToWithCursor(ctx, parentID, replyToID, cursor, limit, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, res)
}

// CreateCommentTree godoc
// @Summary Create a comment tree
// @Description Create a comment tree
// @Tags User - Comments
// @Accept json
// @Produce json
// @Param request body model.CreateCommentTreeRequest true "Comment tree creation request"
// @Success 200 {object} model.CommentTree
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/tree [post]
func (c *CommentController) CreateCommentTree(ctx *gin.Context) {
	var req vo.CreateCommentTreeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		fmt.Println("Invalid request body", err)
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	err := comment.CommentService().CreateCommentTree(ctx, &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, nil)
}

// GetCommentTreeByPostID godoc
// @Summary Get comment tree by post ID
// @Description Get comment tree by post ID
// @Tags User - Comments
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Param parent_id query string false "Parent comment ID"
// @Success 200 {object} model.CommentTree
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/tree/post/{id} [get]
func (c *CommentController) GetCommentTreeByPostID(ctx *gin.Context) {
	postID := ctx.Param("id")
	parentCommentID := ctx.Query("parent_id")
	commentTrees, err := comment.CommentService().GetCommentTreeByPostID(ctx, postID, parentCommentID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, commentTrees)
}
