package post

import (
	"ecom/internal/model"
	"ecom/internal/service/post"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var Post = new(PostController)

type PostController struct{}

func NewPostController() *PostController {
	return &PostController{}
}

// GetUserReactsToPost godoc
// @Summary Get reacts of user to a post with cursor pagination
// @Description Get reacts of user to a post using cursor-based pagination
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Success 200 {object} model.UserReactToPostCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/reacts [get]
// @Param api_key query string true "Api key"
func (c *PostController) GetUserReactsToPost(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	cursor := ctx.Query("cursor")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	comments, err := post.PostService().UserReactToPost(ctx, cursor, limit, postID, apiKey, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post with the provided content
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreatePostRequest true "Post creation request"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts [post]
func (c *PostController) CreatePost(ctx *gin.Context) {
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
	var rawRequest map[string]interface{}
	if err := ctx.ShouldBindJSON(&rawRequest); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	if scheduledAt, exists := rawRequest["scheduled_at"]; exists && scheduledAt == "" {
		rawRequest["scheduled_at"] = nil
	}

	if rawRequest["scheduled_at"] != nil {
		t, err := time.Parse(time.RFC3339, rawRequest["scheduled_at"].(string))
		if err != nil {
			fmt.Println("Error parsing time:", err)
			return
		}
		rawRequest["scheduled_at"] = t
	}

	jsonData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.CreatePostRequest
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	postItem, err := post.PostService().CreatePost(ctx, userInfo.Sub.String(), &req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	if cacheErr := post.PostCacheService().CachePost(ctx, postItem.ID, postItem); cacheErr != nil {
		response.SuccessResponse(ctx, http.StatusCreated, postItem)
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, postItem)
}

// GetPost godoc
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /posts/{id} [get]
func (c *PostController) GetPost(ctx *gin.Context) {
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

	postID := ctx.Param("id")

	//var cachedPost model.PostResponse
	//err = post.PostCacheService().GetCachedPost(ctx, postID, &cachedPost)
	//if err == nil {
	//	response.SuccessResponse(ctx, http.StatusOK, &cachedPost)
	//	return
	//}
	postResponse, err := post.PostService().GetPostByID(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if cacheErr := post.PostCacheService().CachePost(ctx, postID, postResponse); cacheErr != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, cacheErr.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, postResponse)
}

// GetPostWithComments godoc
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} model.PostWithComments
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/post-with-comments [get]
// @Param api_key query string true "Api key"
func (c *PostController) GetPostWithComments(ctx *gin.Context) {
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

	post, err := post.PostService().GetPostByIDWithComments(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, post)
}

// UpdatePost godoc
// @Summary Update a post
// @Description Update a post with the provided content
// @Tags Dashboard - Posts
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
// @Param api_key query string true "Api key"
func (c *PostController) UpdatePost(ctx *gin.Context) {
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
	var req model.UpdatePostRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	postResponse, err := post.PostService().UpdatePost(ctx, postID, userInfo.Sub.String(), &req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, postResponse)
}

// DeletePost godoc
// @Summary Delete a post
// @Description Delete a post by its ID
// @Tags Dashboard - Posts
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
// @Param api_key query string true "Api key"
func (c *PostController) DeletePost(ctx *gin.Context) {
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
	err = post.PostService().DeletePost(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	err = post.PostCacheService().InvalidatePostCache(ctx, postID)
	if err != nil {
		return
	}
	err = post.PostCacheService().InvalidatePostCache(ctx, post.PostCacheService().GeneratePostCacheKey(postID, "with-comments"))
	if err != nil {
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Post was deleted successful",
		"id":      postID,
		"status":  model.PostStatusDeleted,
	})
}

// ListPostsByAdmin godoc
// @Summary List posts by admin
// @Description Get a paginated list of posts by admin
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query vo.ListPostReq true "query"
// @Success 200 {object} model.PostListResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/admin [get]
func (c *PostController) ListPostsByAdmin(ctx *gin.Context) {
	var data vo.ListPostReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	posts, err := post.PostService().ListPostsByAdmin(ctx, data, userInfo.Sub.String(), data.ApiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, posts)
}

// ListPosts godoc
// @Summary List posts
// @Description Get a paginated list of posts
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Success 200 {object} model.CommentCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Param api_key query string true "Api key"
// @Router /posts [get]
func (c *PostController) ListPosts(ctx *gin.Context) {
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

	cursor := ctx.Query("cursor")

	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	comments, err := post.PostService().ListPostsWithCursor(ctx, cursor, limit, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
}

// LikePost godoc
// @Summary Like a post
// @Description Add a like to a post
// @Tags Dashboard - Posts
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
// @Param api_key query string true "Api key"
func (c *PostController) LikePost(ctx *gin.Context) {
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
	err = post.PostService().LikePost(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{"id": postID})
}

// UnlikePost godoc
// @Summary Unlike a post
// @Description Remove a like from a post
// @Tags Dashboard - Posts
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
// @Param api_key query string true "Api key"
func (c *PostController) UnlikePost(ctx *gin.Context) {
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
	err = post.PostService().UnlikePost(ctx, postID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	err = post.PostCacheService().InvalidatePostCache(ctx, postID)
	if err != nil {
		return
	}
	err = post.PostCacheService().InvalidatePostCache(ctx, post.PostCacheService().GeneratePostCacheKey(postID, "with-comments"))
	if err != nil {
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{"id": postID})
}

// GetPostComments godoc
// @Summary Get comments for a post with cursor pagination
// @Description Get comments for a post using cursor-based pagination
// @Tags Dashboard - Posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Param cursor query string false "Cursor for pagination"
// @Param from_comment_id query string false "From comment ID"
// @Param number_of_top query int false "Number of start comments"
// @Param number_of_bottom query int false "Number of end comments"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Success 200 {object} model.CommentCursorResponse
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /posts/{id}/comments [get]
// @Param api_key query string true "Api key"
func (c *PostController) GetPostComments(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	cursor := ctx.Query("cursor")
	apiKey := ctx.Query("api_key")
	fromCommentID := ctx.Query("from_comment_id")
	numberOfStart := ctx.Query("number_of_top")
	numberOfEnd := ctx.Query("number_of_bottom")

	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	ctx.Set("from_comment_id", fromCommentID)
	ctx.Set("number_of_start", numberOfStart)
	ctx.Set("number_of_end", numberOfEnd)

	comments, err := post.PostService().GetPostComments(ctx, postID, cursor, limit, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
}

// GetPostCommentsByTreeNodes godoc
// @Summary Get comments for a post with cursor pagination
// @Description Get comments for a post using cursor-based pagination
// @Tags Dashboard - Posts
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
// @Router /posts/{id}/tree-nodes/comments [get]
// @Param api_key query string true "Api key"
func (c *PostController) GetPostCommentsByTreeNodes(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	postID := ctx.Param("id")
	cursor := ctx.Query("cursor")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	comments, err := post.PostService().GetPostCommentsByTreeNodes(ctx, postID, cursor, limit, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, comments)
}
