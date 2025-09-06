package post

import (
	"ecom/internal/model"
	"ecom/internal/service/social/impl"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	postService impl.IPostService
}

func NewPostController(postService impl.IPostService) *PostController {
	return &PostController{
		postService: postService,
	}
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post with the provided content
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreatePostRequest true "Post creation request"
// @Success 201 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts [post]
func (c *PostController) CreatePost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	var req model.CreatePostRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	post, err := c.postService.CreatePost(ctx, userID, &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusCreated, post)
}

// GetPost godoc
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id} [get]
func (c *PostController) GetPost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	postID := ctx.Param("id")

	post, err := c.postService.GetPostByID(ctx, postID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, post)
}

// GetPostWithComments godoc
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.PostWithComments
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/post-with-comments [get]
func (c *PostController) GetPostWithComments(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	postID := ctx.Param("id")

	post, err := c.postService.GetPostByIDWithComments(ctx, postID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, post)
}

// UpdatePost godoc
// @Summary Update a post
// @Description Update a post with the provided content
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Param request body model.UpdatePostRequest true "Post update request"
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id} [put]
func (c *PostController) UpdatePost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	postID := ctx.Param("id")

	var req model.UpdatePostRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	post, err := c.postService.UpdatePost(ctx, postID, userID, &req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, post)
}

// DeletePost godoc
// @Summary Delete a post
// @Description Delete a post by its ID
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id} [delete]
func (c *PostController) DeletePost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	postID := ctx.Param("id")

	err := c.postService.DeletePost(ctx, postID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// ListPosts godoc
// @Summary List posts
// @Description Get a paginated list of posts
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 10)"
// @Success 200 {object} model.PostListResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts [get]
func (c *PostController) ListPosts(ctx *gin.Context) {
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	posts, err := c.postService.ListPosts(ctx, page, pageSize, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, posts)
}

// LikePost godoc
// @Summary Like a post
// @Description Add a like to a post
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/like [post]
func (c *PostController) LikePost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	postID := ctx.Param("id")

	err := c.postService.LikePost(ctx, postID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// UnlikePost godoc
// @Summary Unlike a post
// @Description Remove a like from a post
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/unlike [post]
func (c *PostController) UnlikePost(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "Unauthorized")
		return
	}

	postID := ctx.Param("id")

	err := c.postService.UnlikePost(ctx, postID, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// GetPostComments godoc
// @Summary Get comments for a post with cursor pagination
// @Description Get comments for a post using cursor-based pagination
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Success 200 {object} model.CommentCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/comments [get]
func (c *PostController) GetPostComments(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)
	postID := ctx.Param("id")
	cursor := ctx.Query("cursor")

	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	comments, err := c.postService.GetPostComments(ctx, postID, cursor, limit, userID)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, comments)
}

func getUserIDFromContext(ctx *gin.Context) string {
	userID, exists := ctx.Get("user_id")
	if !exists {
		return ""
	}

	return userID.(string)
}
