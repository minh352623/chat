package comment

import (
	"ecom/internal/model"
	"ecom/internal/service/social/impl"
	"ecom/pkg/response"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CommentController handles HTTP requests for comments
type CommentController struct {
	commentService impl.CommentService
}

// NewCommentController creates a new comment controller
func NewCommentController(commentService impl.CommentService) *CommentController {
	return &CommentController{
		commentService: commentService,
	}
}

// Helper function to get user ID from context
func getUserIDFromContext(ctx *gin.Context) string {
	userID, exists := ctx.Get("user_id")
	if !exists {
		return ""
	}

	return userID.(string)
}

// CreateComment godoc
// @Summary Create a new comment or reply
// @Description When parent_comment_id is provided, a reply will be created; otherwise a top-level comment on a post.
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateCommentRequest true "Comment creation request"
// @Success 201 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments [post]
func (c *CommentController) CreateComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	var req model.CreateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	comment, err := c.commentService.CreateComment(ctx, userID, &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusCreated, comment)
}

// GetComment godoc
// @Summary Get a comment by ID
// @Description Get a comment by its ID
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id} [get]
func (c *CommentController) GetComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	commentID := ctx.Param("id")

	comment, err := c.commentService.GetComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, comment)
}

// UnpinComment godoc
// @Summary Get a comment by ID
// @Description Get a comment by its ID
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/unpin-comment/{id}/unpin-comment [PUT]
func (c *CommentController) UnpinComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	commentID := ctx.Param("id")

	err := c.commentService.UnpinComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, nil)
}

// PinComment godoc
// @Summary Get a comment by ID
// @Description Get a comment by its ID
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 200 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/pin-comment/{id} [PUT]
func (c *CommentController) PinComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	commentID := ctx.Param("id")

	err := c.commentService.PinComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, nil)
}

// UpdateComment godoc
// @Summary Update a comment
// @Description Update a comment with the provided content
// @Tags comments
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
// @Router /comments/{id} [put]
func (c *CommentController) UpdateComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	commentID := ctx.Param("id")

	var req model.UpdateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	comment, err := c.commentService.UpdateComment(ctx, commentID, userID, &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, comment)
}

// DeleteComment godoc
// @Summary Delete a comment
// @Description Delete a comment by its ID
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id} [delete]
func (c *CommentController) DeleteComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	commentID := ctx.Param("id")

	err := c.commentService.DeleteComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// ListCommentsByPostID godoc
// @Summary List comments for a post
// @Description Get a paginated list of comments for a post
// @Tags comments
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
func (c *CommentController) ListCommentsByPostID(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	postID := ctx.Param("id")
	fmt.Println("Listing comments for post:", postID, "userID:", userID)

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	fmt.Println("Listing comments for post:", postID, "page:", page, "pageSize:", pageSize, "userID:", userID)

	comments, err := c.commentService.ListCommentsByPostID(ctx, postID, page, pageSize, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, comments)
}

// LikeComment godoc
// @Summary Like a comment or reply
// @Description Add a like to a comment or reply
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment or Reply ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id}/like [post]
func (c *CommentController) LikeComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	commentID := ctx.Param("id")

	err := c.commentService.LikeComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// UnlikeComment godoc
// @Summary Unlike a comment or reply
// @Description Remove a like from a comment or reply
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Comment or Reply ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/{id}/unlike [post]
func (c *CommentController) UnlikeComment(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	commentID := ctx.Param("id")

	err := c.commentService.UnlikeComment(ctx, commentID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}
