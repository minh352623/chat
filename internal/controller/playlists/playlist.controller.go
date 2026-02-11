package playlists

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/playlists"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var Playlist = new(PlaylistController)

type PlaylistController struct{}

// GetPlaylistVideosDetailForUser godoc
// @Summary Get playlist videos detail with cursor pagination
// @Description Get playlist videos with cursor-based pagination for users (active, public playlists only)
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param id path string true "Playlist ID"
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Limit per page" default(20)
// @Success 200 {object} model.PlaylistVideosCursorResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/{id}/videos/detail [get]
func (c *PlaylistController) GetPlaylistVideosDetailForUser(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.Unauthorized, "User not authenticated")
		return
	}

	var params model.PlaylistVideosCursorParams

	if cursor := ctx.Query("cursor"); cursor != "" {
		params.Cursor = &cursor
	}

	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			params.Limit = &limit
		}
	}

	playlistID := ctx.Param("id")
	resp, err := playlists.PlaylistService().GetPlaylistVideosWithCursor(ctx, playlistID, params, userInfo.Sub.String(), apiKey)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or access denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// CreatePlaylist godoc
// @Summary Create a new playlist
// @Description Create a new playlist with the provided details
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param playlist body model.CreatePlaylistArgs true "Playlist data"
// @Success 201 {object} model.PlaylistResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard [post]
func (c *PlaylistController) CreatePlaylist(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.CreatePlaylistArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	playlist, err := playlists.PlaylistService().CreatePlaylist(ctx, userInfo, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, playlist)
}

// GetPlaylistByID godoc
// @Summary Get playlist by ID
// @Description Get a playlist by its ID
// @Tags playlists
// @Produce json
// @Param id path string true "Playlist ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} model.PlaylistResponse
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/{id} [get]
func (c *PlaylistController) GetPlaylistByID(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	playlistID := ctx.Param("id")
	userID := ctx.GetString("userID")
	var userIDPtr *string
	if userID != "" {
		userIDPtr = &userID
	}

	playlist, err := playlists.PlaylistService().GetPlaylistByID(ctx, playlistID, userIDPtr, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "Playlist not found")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, playlist)
}

// UpdatePlaylist godoc
// @Summary Update playlist
// @Description Update playlist details
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param playlist body model.UpdatePlaylistArgs true "Playlist update data"
// @Success 200 {object} model.PlaylistResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id} [put]
func (c *PlaylistController) UpdatePlaylist(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	playlistID := ctx.Param("id")

	var args model.UpdatePlaylistArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	playlist, err := playlists.PlaylistService().UpdatePlaylist(ctx, playlistID, userInfo, args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, playlist)
}

// DeletePlaylist godoc
// @Summary Delete playlist
// @Description Soft delete a playlist
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id} [delete]
func (c *PlaylistController) DeletePlaylist(ctx *gin.Context) {
	playlistID := ctx.Param("id")

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	err = playlists.PlaylistService().DeletePlaylist(ctx, playlistID, userInfo)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Playlist deleted successfully"})
}

// GetPlaylistsWithPagination godoc
// @Summary Get playlists with pagination (Dashboard)
// @Description Get playlists with pagination for dashboard users
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param status query string false "Playlist status"
// @Param visibility query string false "Playlist visibility"
// @Param created_by query string false "Creator user ID"
// @Param search query string false "Search term"
// @Param sort query string false "Sort field"
// @Param tags query []string false "Tags filter"
// @Success 200 {object} model.PlaylistPaginationResponse
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard [get]
func (c *PlaylistController) GetPlaylistsWithPagination(ctx *gin.Context) {
	var params model.PlaylistPaginationParams

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	if pageStr := ctx.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			params.Page = &page
		}
	}

	if pageSizeStr := ctx.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			params.PageSize = &pageSize
		}
	}

	if status := ctx.Query("status"); status != "" {
		statusEnum := model.PlaylistStatus(status)
		params.Status = &statusEnum
	}

	if visibility := ctx.Query("visibility"); visibility != "" {
		visibilityEnum := model.PlaylistVisibility(visibility)
		params.Visibility = &visibilityEnum
	}

	if createdBy := ctx.Query("created_by"); createdBy != "" {
		params.CreatedBy = &createdBy
	}

	if search := ctx.Query("search"); search != "" {
		params.Search = &search
	}

	if sort := ctx.Query("sort"); sort != "" {
		params.Sort = &sort
	}

	if tags := ctx.QueryArray("tags"); len(tags) > 0 {
		params.Tags = tags
	}

	userID := userInfo.Sub.String()

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	resp, err := playlists.PlaylistService().GetPlaylistsWithPagination(ctx, params, &userID, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// GetPlaylistsWithCursor godoc
// @Summary Get playlists with cursor pagination (Users)
// @Description Get playlists with cursor-based pagination for regular users
// @Tags playlists
// @Produce json
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Limit per page" default(20)
// @Param status query string false "Playlist status"
// @Param visibility query string false "Playlist visibility"
// @Param search query string false "Search term"
// @Param sort query string false "Sort field"
// @Param api_key query string true "Api key"
// @Param tags query []string false "Tags filter"
// @Success 200 {object} model.PlaylistCursorResponse
// @Failure 500 {object} map[string]interface{}
// @Router /playlists [get]
func (c *PlaylistController) GetPlaylistsWithCursor(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params model.PlaylistCursorParams

	if cursor := ctx.Query("cursor"); cursor != "" {
		params.Cursor = &cursor
	}

	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			params.Limit = &limit
		}
	}

	if status := ctx.Query("status"); status != "" {
		statusEnum := model.PlaylistStatus(status)
		params.Status = &statusEnum
	}

	if visibility := ctx.Query("visibility"); visibility != "" {
		visibilityEnum := model.PlaylistVisibility(visibility)
		params.Visibility = &visibilityEnum
	}

	if search := ctx.Query("search"); search != "" {
		params.Search = &search
	}

	if sort := ctx.Query("sort"); sort != "" {
		params.Sort = &sort
	}

	if tags := ctx.QueryArray("tags"); len(tags) > 0 {
		params.Tags = tags
	}

	userID := userInfo.Sub.String()

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	resp, err := playlists.PlaylistService().GetPlaylistsWithCursor(ctx, params, &userID, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// GetMyPlaylists godoc
// @Summary Get my playlists
// @Description Get playlists created by the authenticated user
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Limit per page" default(20)
// @Param status query string false "Playlist status"
// @Param visibility query string false "Playlist visibility"
// @Param search query string false "Search term"
// @Param sort query string false "Sort field"
// @Param sorted query string false "Sorted field"
// @Param tags query []string false "Tags filter"
// @Success 200 {object} model.PlaylistCursorResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/my [get]
func (c *PlaylistController) GetMyPlaylists(ctx *gin.Context) {
	var params model.PlaylistCursorParams

	if cursor := ctx.Query("cursor"); cursor != "" {
		params.Cursor = &cursor
	}

	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			params.Limit = &limit
		}
	}

	if status := ctx.Query("status"); status != "" {
		statusEnum := model.PlaylistStatus(status)
		params.Status = &statusEnum
	}

	if visibility := ctx.Query("visibility"); visibility != "" {
		visibilityEnum := model.PlaylistVisibility(visibility)
		params.Visibility = &visibilityEnum
	}

	if search := ctx.Query("search"); search != "" {
		params.Search = &search
	}

	if sort := ctx.Query("sort"); sort != "" {
		params.Sort = &sort
	}

	if sorted := ctx.Query("sorted"); sorted != "" {
		params.Sorted = &sorted
	}

	if tags := ctx.QueryArray("tags"); len(tags) > 0 {
		params.Tags = tags
	}

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	resp, err := playlists.PlaylistService().GetMyPlaylists(ctx, userInfo.Sub.String(), params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// AddVideoToPlaylist godoc
// @Summary Add video to playlist
// @Description Add a video to a playlist
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param video body model.AddVideoToPlaylistArgs true "Video data"
// @Success 201 {object} model.PlaylistVideoResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos [post]
func (c *PlaylistController) AddVideoToPlaylist(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "User not authenticated")
		return
	}
	playlistID := ctx.Param("id")

	var args model.AddVideoToPlaylistArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	video, err := playlists.PlaylistService().AddVideoToPlaylist(ctx, playlistID, userInfo.Sub.String(), args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		if err.Error() == "mongo: duplicate key" {
			response.ErrorResponse(ctx, http.StatusConflict, "Video already exists in playlist")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, video)
}

// RemoveVideoFromPlaylist godoc
// @Summary Remove video from playlist
// @Description Remove a video from a playlist
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param videoId path string true "Video ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos/{videoId} [delete]
func (c *PlaylistController) RemoveVideoFromPlaylist(ctx *gin.Context) {
	playlistID := ctx.Param("id")
	videoID := ctx.Param("videoId")

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	args := model.RemoveVideoFromPlaylistArgs{
		VideoID: videoID,
	}

	err = playlists.PlaylistService().RemoveVideoFromPlaylist(ctx, playlistID, userInfo.Sub.String(), args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Video removed from playlist successfully"})
}

// UpdateVideoPosition godoc
// @Summary Update video position in playlist
// @Description Update the position of a video in a playlist
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param videoId path string true "Video ID"
// @Param position body model.UpdateVideoPositionArgs true "Position data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos/{videoId}/position [put]
func (c *PlaylistController) UpdateVideoPosition(ctx *gin.Context) {
	playlistID := ctx.Param("id")
	videoID := ctx.Param("videoId")

	var args model.UpdateVideoPositionArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	args.VideoID = videoID

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	err = playlists.PlaylistService().UpdateVideoPosition(ctx, playlistID, userInfo.Sub.String(), args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Video position updated successfully"})
}

// GetPlaylistVideos godoc
// @Summary Get playlist videos
// @Description Get all videos in a playlist
// @Tags playlists
// @Produce json
// @Param id path string true "Playlist ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param sort query int false "Sort order (1 for ASC, -1 for DESC)" default(1)
// @Success 200 {object} model.PlaylistVideosPaginationResponse
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Router /playlists/{id}/videos [get]
func (c *PlaylistController) GetPlaylistVideos(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	playlistID := ctx.Param("id")

	var params model.PlaylistVideosPaginationParams

	if pageStr := ctx.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			params.Page = &page
		}
	}

	if pageSizeStr := ctx.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			params.PageSize = &pageSize
		}
	}

	if sortStr := ctx.Query("sort"); sortStr != "" {
		if sort, err := strconv.Atoi(sortStr); err == nil {
			params.Sort = &sort
		}
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	userID := userInfo.Sub.String()

	resp, err := playlists.PlaylistService().GetPlaylistVideos(ctx, playlistID, params, &userID, apiKey)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or access denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// GetPlaylistVideosDetail godoc
// @Summary Get playlist videos detail
// @Description Get playlist info with full playlist videos for dashboard
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Success 200 {object} model.PlaylistWithVideos
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos/detail [get]
func (c *PlaylistController) GetPlaylistVideosDetail(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.Unauthorized, "User not authenticated")
		return
	}

	playlistID := ctx.Param("id")
	resp, err := playlists.PlaylistService().GetPlaylistVideosDetail(ctx, playlistID, userInfo.Sub.String())
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or access denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, resp)
}

// BatchAddVideosToPlaylist godoc
// @Summary Batch add videos to playlist
// @Description Add multiple videos to a playlist
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param videos body model.BatchAddVideosToPlaylistsArgs true "Video IDs"
// @Success 201 {object} []model.PlaylistVideoResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/videos/batch [post]
func (c *PlaylistController) BatchAddVideosToPlaylist(ctx *gin.Context) {
	var args model.BatchAddVideosToPlaylistsArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	userID := userInfo.Sub.String()

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	playlistResponse := make(map[string]model.BatchAddVideosResult)
	global.Logger.Info("BatchAddVideosToPlaylist request", zap.Any("playlistIDs", args.PlaylistIDs), zap.Any("videoIDs", args.VideoIDs))

	for _, playlistID := range args.PlaylistIDs {
		wg.Add(1)
		go func(pid string) {
			defer wg.Done()
			videos, err := playlists.PlaylistService().BatchAddVideosToPlaylist(ctx, pid, userID, model.BatchAddVideosToPlaylistArgs{
				VideoIDs: args.VideoIDs,
			})

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				global.Logger.Error("BatchAddVideosToPlaylist error", zap.String("playlistID", pid), zap.Error(err))
				errMsg := "Failed to add videos"
				if err.Error() == "mongo: no documents in result" {
					errMsg = "Playlist not found or permission denied"
				}
				playlistResponse[pid] = model.BatchAddVideosResult{
					Videos:  []model.PlaylistVideoResponse{},
					Success: false,
					Error:   errMsg,
				}
			} else {
				if videos == nil {
					videos = []model.PlaylistVideoResponse{}
				}
				playlistResponse[pid] = model.BatchAddVideosResult{
					Videos:  videos,
					Success: true,
				}
			}
		}(playlistID)
	}
	wg.Wait()

	response.SuccessResponse(ctx, http.StatusCreated, playlistResponse)
}

// BatchRemoveVideosFromPlaylist godoc
// @Summary Batch remove videos from playlist
// @Description Remove multiple videos from a playlist
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param videos body model.BatchRemoveVideosFromPlaylistArgs true "Video IDs"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos/batch [delete]
func (c *PlaylistController) BatchRemoveVideosFromPlaylist(ctx *gin.Context) {
	playlistID := ctx.Param("id")

	var args model.BatchRemoveVideosFromPlaylistArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	userID := ctx.GetString("userID")
	if userID == "" {
		response.ErrorResponse(ctx, response.Unauthorized, "User not authenticated")
		return
	}

	err := playlists.PlaylistService().BatchRemoveVideosFromPlaylist(ctx, playlistID, userID, args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Videos removed from playlist successfully"})
}

// ReorderPlaylistVideos godoc
// @Summary Reorder playlist videos
// @Description Reorder videos in a playlist
// @Tags playlists
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param positions body model.ReorderPlaylistVideosArgs true "Video positions"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/videos/reorder [put]
func (c *PlaylistController) ReorderPlaylistVideos(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	playlistID := ctx.Param("id")

	var args model.ReorderPlaylistVideosArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	err = playlists.PlaylistService().ReorderPlaylistVideos(ctx, playlistID, userInfo.Sub.String(), args)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			response.ErrorResponse(ctx, response.NotFound, "Playlist not found or permission denied")
			return
		}
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Playlist videos reordered successfully"})
}

// GetReelDetailByPlaylistVideoID godoc
// @Summary Get reel detail by playlist video ID
// @Description Get detailed reel information using playlist video ID (no API key required for dashboard)
// @Tags playlists
// @Produce json
// @Param playlistVideoId path string true "Playlist Video ID"
// @Security bearerToken
// @Success 200 {object} model.ReelResponse
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/video/{playlistVideoId} [get]
func (c *PlaylistController) GetReelDetailByPlaylistVideoID(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	playlistVideoID := ctx.Param("playlistVideoId")
	playlistVideo, err := playlists.PlaylistService().GetPlaylistVideoByID(ctx, playlistVideoID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "Playlist video not found")
		return
	}

	reelDetail, err := playlists.PlaylistService().GetReelDetailForDashboard(ctx, playlistVideo.VideoID)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelDetail)
}

// GetDashboardStats godoc
// @Summary Get dashboard playlist statistics
// @Description Get playlist statistics for dashboard
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Success 200 {object} model.DashboardPlaylistStats
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/stats [get]
func (c *PlaylistController) GetDashboardStats(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	stats, err := playlists.PlaylistService().GetDashboardStats(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, stats)
}

// GetPlaylistStats godoc
// @Summary Get playlist statistics
// @Description Get statistics for a specific playlist
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Success 200 {object} model.PlaylistStats
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/dashboard/{id}/stats [get]
func (c *PlaylistController) GetPlaylistStats(ctx *gin.Context) {
	playlistID := ctx.Param("id")

	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	stats, err := playlists.PlaylistService().GetPlaylistStats(ctx, playlistID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, "Playlist not found")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, stats)
}

// MergePlatforms godoc
// @Summary Get playlist by ID
// @Description Get a playlist by its ID
// @Tags playlists
// @Produce json
// @Security bearerToken
// @Param id path string true "Playlist ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} model.PlaylistResponse
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /playlists/{id}/merge-platforms [POST]
func (c *PlaylistController) MergePlatforms(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	playlistID := ctx.Param("id")

	playlistsData, err := playlists.PlaylistService().MergePlaylists(ctx, userInfo.Sub.String(), playlistID)

	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, playlistsData)
}
