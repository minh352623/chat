package comment

import (
	"ecom/internal/model"
	"ecom/internal/service/comment"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var Comment = new(CommentController)

type CommentController struct{}

func NewCommentController() *CommentController {
	return &CommentController{}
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.CreateCommentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	comment, err := comment.CommentService().CreateComment(ctx, userInfo.Sub.String(), &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, comment)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	comment, err := comment.CommentService().GetComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comment)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	err = comment.CommentService().UnpinComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	err = comment.CommentService().PinComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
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

	comment, err := comment.CommentService().UpdateComment(ctx, commentID, userInfo.Sub.String(), &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comment)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	err = comment.CommentService().DeleteComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	fmt.Println("Listing comments for post:", postID, "userID:", userInfo.Sub.String())

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	fmt.Println("Listing comments for post:", postID, "page:", page, "pageSize:", pageSize, "userID:", userInfo.Sub.String())

	comments, err := comment.CommentService().ListCommentsByPostID(ctx, postID, page, pageSize, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	err = comment.CommentService().LikeComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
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
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	commentID := ctx.Param("id")

	err = comment.CommentService().UnlikeComment(ctx, commentID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusNoContent, nil)
}

// GetPinnedCommentByPostID godoc
// @Summary Get pinned comment for a post
// @Description Get the pinned comment for a specific post by post ID
// @Tags comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.CommentReply
// @Success 204 "No pinned comment found"
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /comments/post/{id}/pinned [get]
func (c *CommentController) GetPinnedCommentByPostID(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")

	pinnedComment, err := comment.CommentService().GetPinnedCommentByPostID(ctx, postID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if pinnedComment == nil {
		response.SuccessResponse(ctx, http.StatusNoContent, nil)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, pinnedComment)
}
