package reels

import (
	"bytes"
	"ecom/global"
	"ecom/internal/mapper"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/logs"
	"ecom/internal/service/peertube"
	"ecom/internal/service/redis"
	"ecom/internal/service/reels"
	"ecom/internal/service/user"
	"ecom/internal/utils"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

var Reels = new(ReelController)

type ReelController struct{}

func NewReelController() *ReelController {
	return &ReelController{}
}

// CreateArticleForUser CreateArticle godoc
// @Summary Create a new article reel
// @Description Create a new article reel with image media (creates pending record for approval)
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param body body model.CreateArticleForUserArgs true "Create Article Reel For dashboard"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/article [post]
// @Security bearerToken
func (c *ReelController) CreateArticleForUser(ctx *gin.Context) {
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

	var reelArgs model.CreateArticleForUserArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if reelArgs.Types != nil && *reelArgs.Types != model.PostArticleType {
		response.ErrorResponse(ctx, response.BadRequest, "This endpoint only accepts article type reels")
		return
	}

	newReel, err := reels.ReelDashboardHandlerService().CreateArticleForUser(ctx, *userInfo, reelArgs, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReel)
}

// ListsForDashboard ListActivities godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard [get]
func (c *ReelController) ListsForDashboard(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	var cursorParams model.ReelPaginationParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	userID := userInfo.Sub.String()
	var res *model.ReelPaginationResponse

	if cursorParams.ApprovingStatus != "" {
		switch cursorParams.ApprovingStatus {
		case model.ReelApprovingStatusPending:
		case model.ReelApprovingStatusApproved:
		case model.ReelApprovingStatusRejected:
		case model.ReelApprovingStatusScheduled:
			break
		default:
			cursorParams.Status = model.Published
			break
		}
	}
	res, err = reels.ReelDashboardInfoService().GetReelsWithCursorForDashboard(ctx, userID, cursorParams)

	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// CreateReelForDashboard CreatePost godoc
// @Summary Create a new reel
// @Description Create a new reel with the provided content and media files
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query []string true "Api keys"
// @Param body body model.CreateReelForDashboardArgs true "Create Pending Reel For dashboard"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard [post]
// @Security bearerToken
func (c *ReelController) CreateReelForDashboard(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKeys := ctx.QueryArray("api_key")
	if len(apiKeys) == 0 {
		response.ErrorResponse(ctx, response.BadRequest, "Api keys are required")
		return
	}

	var reelArgs model.CreateReelForDashboardArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	newReal, err := reels.ReelDashboardHandlerService().CreateReelForDashboard(ctx, *userInfo, reelArgs, apiKeys)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReal)
}

// CreateReelForAdmin CreatePost godoc
// @Summary Create a new reel
// @Description Create a new reel with the provided content and media files
// @Tags Admin - Reels
// @Accept multipart/form-data
// @Produce json
// @Security bearerToken
// @Param content formData string false "Reel content"
// @Param title formData string true "Reel title"
// @Param media formData file false "Media files"
// @Param thumbnail formData file false "Thumbnail files"
// @Param sound formData file false "Sound file"
// @Param info formData string false "Additional info"
// @Param approved_status formData string false "Approve status info"
// @Param value formData string false "Value"
// @Param description formData string false "Description"
// @Param tags formData []string false "Video tags (1-5 tags, each 2-30 characters, unique)" collectionFormat(multi) minItems(1) maxItems(4) minLength(2) maxLength(30) uniqueItems(true)
// @Param status formData string false "Status" Enums(published, draft, private, archived) default(published)
// @Param participants formData []string false "Participants" collectionFormat(multi)
// @Param is_allow_comment formData bool false "Allow comments" default(true)
// @Param scheduled_at formData string false "Scheduled at (RFC3339 format)"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin [post]
// @Security bearerToken
func (c *ReelController) CreateReelForAdmin(ctx *gin.Context) {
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

	rawRequest := map[string]interface{}{
		"Content":         ctx.PostForm("content"),
		"Title":           ctx.PostForm("title"),
		"Info":            ctx.PostForm("info"),
		"Value":           ctx.PostForm("value"),
		"Description":     ctx.PostForm("description"),
		"approved_status": ctx.PostForm("approved_status"),
		"ScheduledAt":     ctx.PostForm("scheduled_at"),
		"Tags":            ctx.PostFormArray("tags"),
		"Status":          model.ReelStatus(ctx.DefaultPostForm("status", "published")),
		"Participants":    ctx.PostFormArray("participants"),
		"IsAllowComment":  ctx.PostForm("is_allow_comment") != "false",
	}

	if scheduledAt, exists := rawRequest["scheduled_at"]; exists && scheduledAt == "" {
		delete(rawRequest, "scheduled_at")
	}

	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}
	reader := bytes.NewReader(jsonRawData)
	ctx.Request.Body = io.NopCloser(reader)

	var reelArgs model.CreateReelArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if reelArgs.ScheduledAt != nil {
		parsedTime := *reelArgs.ScheduledAt
		t, err := time.Parse(time.RFC3339, parsedTime.String())
		if err != nil {
			fmt.Println("Error parsing time:", err)
			return
		}
		reelArgs.ScheduledAt = &t
	}

	if form, err := ctx.MultipartForm(); err == nil {
		if files := form.File["media"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "video") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)

			reelArgs.Media = append(reelArgs.Media, model.FileUpload{
				StrBase64: "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String,
				ByteFile:  fileBytes,
				Filename:  &file.Filename,
			})
		}
		if files := form.File["thumbnail"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "image") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)
			reelArgs.Thumbnail = model.FileUpload{
				StrBase64: "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String,
				ByteFile:  fileBytes,
			}
		}
		if files := form.File["sound"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "audio") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)
			reelArgs.Sound = "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String
		}
	}

	jsonData, err := json.Marshal(reelArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.CreateReelArgs
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	newReal, err := reels.ReelHandlerService().CreateReel(ctx, *userInfo, req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReal)
}

// NotifyVideoView godoc
// @Summary Notify video view
// @Description Notify that a user is watching a video
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param api_key query string true "api_key"
// @Param request body model.NotifyVideoViewRequest true "View notification request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/notify-views [post]
func (c *ReelController) NotifyVideoView(ctx *gin.Context) {
	// Get user info from context
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	// Get reel ID from path
	reelID := ctx.Param("id")
	if reelID == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Reel ID is required")
		return
	}

	var (
		req         model.NotifyVideoViewRequest
		detailVideo *model.ReelResponse
	)
	cacheKey := fmt.Sprintf("video_session:%s:%s", userInfo.Sub.String(), reelID)
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body")
		return
	}

	userMapping, err := peertube.PeerTubeService().GetPeerTubeUserMapping(ctx, userInfo.Sub.String(), *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusNotFound, "Failed to get user mapping")
		return
	}

	detailVideo, _ = reels.ReelInfoService().GetReelByID(ctx, reelID, userInfo.Sub.String(), apiKey, *userInfo)
	if detailVideo == nil {
		response.ErrorResponse(ctx, http.StatusNotFound, "Failed to get reel detail")
		return
	}
	sessionID := uuid.New().String()
	currentTime := int64(0)
	cacheValue, err := redis.RedisService().Get(ctx, cacheKey)
	if err == nil && cacheValue != "" {
		var data model.CachedVideoSession
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			now := time.Now().Unix()
			currentTime = now - data.CurrentTime
			sessionID = data.SessionID
		}
	} else {
		duration := *detailVideo.Media[0].Duration
		fmt.Println(time.Second*time.Duration(duration), "CachedSeconds")
		jsonRes, _ := json.Marshal(model.CachedVideoSession{
			SessionID:   sessionID,
			CurrentTime: time.Now().Unix(),
		})

		if err := redis.RedisService().Set(ctx, cacheKey, string(jsonRes), time.Second*time.Duration(duration)); err != nil {
			global.Logger.Error("Failed to cache session ID", zap.Error(err))
		}
	}

	if err := peertube.PeerTubeService().NotifyVideoView(
		ctx,
		reelID,
		currentTime,
		userMapping,
		sessionID,
	); err != nil {
		response.ErrorResponse(ctx, http.StatusNotFound, "Failed to notify video view: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, "View notification sent")
}

// StatsVideos Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/overview [get]
func (c *ReelController) StatsVideos(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	res, err := reels.ReelDashboardInfoService().StatsOverview(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetComprehensiveDashboardStats godoc
// @Summary Get comprehensive dashboard statistics
// @Description Get detailed analytics and statistics for the reel dashboard including engagement metrics, growth metrics, trending content, and user activity
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period for stats (day, week, month, quarter, year)" default(week)
// @Param start_date query string false "Start date for custom date range (RFC3339 format)"
// @Param end_date query string false "End date for custom date range (RFC3339 format)"
// @Param metrics query []string false "Specific metrics to include"
// @Param limit query int false "Limit for top performers lists" default(10)
// @Success 200 {object} model.DashboardStatsResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/comprehensive [get]
func (c *ReelController) GetComprehensiveDashboardStats(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.DashboardStatsRequest

	// Parse query parameters
	if period := ctx.Query("period"); period != "" {
		req.Period = period
	}

	if startDateStr := ctx.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			req.StartDate = &startDate
		}
	}

	if endDateStr := ctx.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			req.EndDate = &endDate
		}
	}

	if metrics := ctx.QueryArray("metrics"); len(metrics) > 0 {
		req.Metrics = metrics
	}

	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			req.Limit = limit
		}
	}

	res, err := reels.ReelDashboardInfoService().GetComprehensiveDashboardStats(ctx, req)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetEngagementMetrics godoc
// @Summary Get engagement metrics
// @Description Get detailed engagement metrics including averages, ratios, and user interaction statistics
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period (day, week, month, quarter, year)" default(week)
// @Success 200 {object} model.EngagementMetrics
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/engagement [get]
func (c *ReelController) GetEngagementMetrics(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	period := ctx.DefaultQuery("period", "week")

	res, err := reels.ReelDashboardInfoService().GetEngagementMetrics(ctx, period)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetContentMetrics godoc
// @Summary Get content metrics
// @Description Get content statistics including content types, status distribution, and tag analytics
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period (day, week, month, quarter, year)" default(week)
// @Success 200 {object} model.ContentMetrics
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/content [get]
func (c *ReelController) GetContentMetrics(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	period := ctx.DefaultQuery("period", "week")

	res, err := reels.ReelDashboardInfoService().GetContentMetrics(ctx, period)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetGrowthMetrics godoc
// @Summary Get growth metrics
// @Description Get growth analytics including new content trends, user growth, and engagement growth rates
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period (day, week, month, quarter, year)" default(week)
// @Success 200 {object} model.GrowthMetrics
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/growth [get]
func (c *ReelController) GetGrowthMetrics(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	period := ctx.DefaultQuery("period", "week")

	res, err := reels.ReelDashboardInfoService().GetGrowthMetrics(ctx, period)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetTrendingMetrics godoc
// @Summary Get trending metrics
// @Description Get trending content analysis including trending reels, viral content, and popular topics
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param limit query int false "Limit for trending items" default(10)
// @Success 200 {object} model.TrendingMetrics
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/trending [get]
func (c *ReelController) GetTrendingMetrics(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	limitStr := ctx.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}

	res, err := reels.ReelDashboardInfoService().GetTrendingMetrics(ctx, limit)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetUserActivityStats godoc
// @Summary Get user activity statistics
// @Description Get user activity metrics including active users, new users, and top contributors
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period (day, week, month, quarter, year)" default(week)
// @Success 200 {object} model.UserActivityStats
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/user-activity [get]
func (c *ReelController) GetUserActivityStats(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	period := ctx.DefaultQuery("period", "week")

	res, err := reels.ReelDashboardInfoService().GetUserActivityStats(ctx, period)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetTopPerformers godoc
// @Summary Get top performing reels
// @Description Get top performing reels across different metrics (views, likes, comments, shares)
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param limit query int false "Limit for top performers" default(10)
// @Success 200 {object} model.TopPerformersStats
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/top-performers [get]
func (c *ReelController) GetTopPerformers(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	limitStr := ctx.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}

	res, err := reels.ReelDashboardInfoService().GetTopPerformers(ctx, limit)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetTimeSeriesData godoc
// @Summary Get time series data
// @Description Get time series data for analytics charts and graphs
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param period query string false "Time period (day, week, month)" default(week)
// @Success 200 {object} []model.TimeSeriesDataPoint
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/stats/timeseries [get]
func (c *ReelController) GetTimeSeriesData(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	period := ctx.DefaultQuery("period", "week")

	res, err := reels.ReelDashboardInfoService().GetTimeSeriesData(ctx, period)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetPendingReels godoc
// @Summary Get pending reels with pagination
// @Description Get pending reels from the reels_pending_status collection with pagination support
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Success 200 {object} model.ReelPaginationResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/pending [get]
func (c *ReelController) GetPendingReels(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var paginationParams model.ReelPaginationParams

	if err := ctx.ShouldBindQuery(&paginationParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelInfoService().GetPendingReelsWithPagination(ctx, apiKey, paginationParams)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetCommentByID Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param comment_id path string true "Comment id"
// @Param cursor query string false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/comments/{comment_id} [get]
func (c *ReelController) GetCommentByID(ctx *gin.Context) {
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

	commentStrID := ctx.Param("comment_id")
	if commentStrID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "comment_id is required")
		return
	}

	reelID := ctx.Param("id")

	commentID, _ := strconv.Atoi(commentStrID)

	cursor := ctx.Query("cursor")
	limitStr := ctx.Query("limit")

	limit, _ := strconv.Atoi(limitStr)

	res, err := reels.ReelInfoService().GetReelCommentByID(ctx, reelID, commentID, apiKey, userInfo, limit, &cursor)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// MarkAllReelNotificationsAsRead godoc
// @Summary Mark all reel notifications as read
// @Description Marks all notifications for a specific reel as read for the current user
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.MarkAllReelNotificationsReadRequest true "Reel ID to mark notifications as read"
// @Success 200 {object} response.ResponseData{data=map[string]interface{}} "Success response with count of marked notifications"
// @Failure 400 {object} response.ResponseData "Bad request"
// @Failure 401 {object} response.ResponseData "Unauthorized"
// @Failure 500 {object} response.ResponseData "Internal server error"
// @Router /reels/comments/notifications/read-all [post]
// @Param api_key query string true "API Key"
func (c *ReelController) MarkAllReelNotificationsAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var req model.MarkAllReelNotificationsReadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body")
		return
	}

	count, err := reels.ReelHandlerService().MarkAllReelNotificationsAsRead(ctx, req.ReelID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark notifications as read")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Notifications marked as read",
		"count":   count,
	})
}

// MarkReelCommentNotificationsAsRead godoc
// @Summary Mark reel comment notifications as read
// @Description Marks one or more reel comment notifications as read
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.MarkReelCommentNotificationsReadRequest true "Notification IDs to mark as read"
// @Success 200 {object} response.ResponseData{data=map[string]interface{}} "Success response"
// @Failure 400 {object} response.ResponseData "Bad request"
// @Failure 401 {object} response.ResponseData "Unauthorized"
// @Failure 500 {object} response.ResponseData "Internal server error"
// @Router /reels/comments/notifications/read [post]
// @Param api_key query string true "API Key"
func (c *ReelController) MarkReelCommentNotificationsAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req model.MarkReelCommentNotificationsReadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	err = reels.ReelHandlerService().MarkCommentNotificationAsRead(ctx, req.NotificationIDs, userInfo.Sub.String())

	if err != nil {
		response.SuccessResponse(ctx, http.StatusNotFound, map[string]interface{}{
			"success": false,
			"message": "No notifications marked as read",
		})
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Notifications marked as read",
	})
}

// LikeReel godoc
// @Summary Like a post
// @Description Add a like to a post
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} response.ResponseData{data=map[string]interface{}}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/like [post]
// @Param api_key query string true "Api key"
func (c *ReelController) LikeReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	err = reels.ReelHandlerService().LikeReel(ctx, reelID, userInfo.Sub.String(), apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	redis.RedisService().Del(ctx, fmt.Sprintf("reels:%s:%s", reelID, "reel_response"))

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{"id": reelID})
}

// UnlikeReel godoc
// @Summary Unlike a post
// @Description Remove a like from a post
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Post ID"
// @Success 200 {object} response.ResponseData{data=map[string]interface{}}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/unlike [post]
// @Param api_key query string true "Api key"
func (c *ReelController) UnlikeReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	err = reels.ReelHandlerService().UnLikeReel(ctx, reelID, userInfo.Sub.String(), apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	redis.RedisService().Del(ctx, fmt.Sprintf("reels:%s:%s", reelID, "reel_response"))

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{"id": reelID})
}

// CreateComment godoc
// @Summary Create a new comment or reply
// @Tags User - Comments
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateReelComment true "Comment creation request"
// @Param id path string true "Reel ID"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.CommentReply
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/comments [post]
func (c *ReelController) CreateComment(ctx *gin.Context) {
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
	reelId := ctx.Param("id")
	if reelId == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Reel ID is required")
		return
	}

	var rawRequest map[string]interface{}
	if err := ctx.ShouldBindJSON(&rawRequest); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	if _, ok := rawRequest["reply_to_comment_id"]; ok {
		rawReplyToID := rawRequest["reply_to_comment_id"]

		if reflect.TypeOf(rawReplyToID) == reflect.TypeOf(1.0) {
			rawRequest["reply_to_comment_id"] = int(rawReplyToID.(float64))
		} else {
			parseInt, _ := strconv.Atoi(rawReplyToID.(string))
			rawRequest["reply_to_comment_id"] = &parseInt
		}
	}

	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}

	reader := bytes.NewReader(jsonRawData)
	ctx.Request.Body = io.NopCloser(reader)
	var req model.CreateReelComment

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body")
		return
	}

	createReq := model.CreateReelCommentRequest{
		ReelID:           reelId,
		ReplyToCommentID: req.ReplyToCommentID,
		Content:          req.Content,
	}

	var (
		wg            sync.WaitGroup
		commenterInfo *vo.UserDto
		commentItem   *model.PeerTubeComment
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		commenterInfo, err = user.UserService().GetUserByID(ctx, userInfo.Sub.String(), apiKey)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		commentItem, err = reels.ReelHandlerService().CreateReelCommentInPeerTube(ctx, reelId, &createReq, userInfo.Sub.String(), apiKey, *userInfo)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	commentResponse := reels.ReelInfoService().ConvertPeerTubeCommentToCommentReply(commentItem)
	isOwner := true
	commentResponse.IsOwner = &isOwner
	commentResponse.Commenter = model.AuthorBaseInfoDto{
		ID:        userInfo.Sub,
		Email:     commenterInfo.Email,
		FirstName: commenterInfo.FirstName,
		LastName:  commenterInfo.LastName,
		Avatar:    commenterInfo.Avatar,
	}
	commentResponse.ReelID = reelId
	commentResponse.CommenterID = userInfo.Sub.String()
	redis.RedisService().Del(ctx, fmt.Sprintf("reels:%s:%s", reelId, "reel_response"))

	response.SuccessResponse(ctx, http.StatusCreated, commentResponse)
}

// DeleteComment godoc
// @Summary Delete a comment
// @Tags User - Comments
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param comment_id path string true "Comment id"
// @Param api_key query string true "Api key"
// @Success 200 {object} response.ResponseData{data=map[string]interface{}}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/comments/{comment_id} [delete]
func (c *ReelController) DeleteComment(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	commentStrID := ctx.Param("comment_id")
	if commentStrID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "comment_id is required")
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	commentID, err := strconv.Atoi(commentStrID)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "invalid comment_id")
		return
	}

	err = reels.ReelHandlerService().DeleteReelComment(ctx, reelID, commentID, userInfo.Sub.String(), apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	redis.RedisService().Del(ctx, fmt.Sprintf("reels:%s:%s", reelID, "reel_response"))

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{"id": commentStrID})
}

// UpdateReelForAdmin godoc
// @Summary Update a reel
// @Description Update a post with the provided content
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param content formData string true "Reel content"
// @Param title formData string true "Reel title"
// @Param media formData file false "Media files"
// @Param thumbnail formData file false "Thumbnail file"
// @Param sound formData file false "Sound file"
// @Param info formData string false "Additional info"
// @Param value formData string false "Value"
// @Param description formData string false "Description"
// @Param tags formData []string false "Tags" collectionFormat(multi)
// @Param is_allow_comment formData bool false "Allow comments" default(true)
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [put]
// @Param api_key query string true "Api key"
func (c *ReelController) UpdateReelForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelId := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	rawRequest := map[string]interface{}{}

	if ctx.PostForm("content") != "" {
		rawRequest["Content"] = ctx.PostForm("content")
	}
	if ctx.PostForm("title") != "" {
		rawRequest["Title"] = ctx.PostForm("title")
	}
	if ctx.PostForm("Value") != "" {
		rawRequest["Value"] = ctx.PostForm("Value")
	}
	if ctx.PostForm("description") != "" {
		rawRequest["Description"] = ctx.PostForm("description")
	}
	if ctx.PostForm("is_allow_comment") != "" {
		rawRequest["IsAllowComment"] = ctx.PostForm("is_allow_comment")
	}
	if ctx.PostForm("tags") != "" {
		rawRequest["Tags"] = ctx.PostForm("tags")
	}

	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}
	reader := bytes.NewReader(jsonRawData)
	ctx.Request.Body = io.NopCloser(reader)

	var reelArgs model.UpdateReelArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if form, err := ctx.MultipartForm(); err == nil {
		if files := form.File["media"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "video") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := base64.StdEncoding.EncodeToString(fileBytes)

				reelArgs.Media = append(reelArgs.Media, "data:"+http.DetectContentType(fileBytes)+";base64,"+base64String)
			}
		}
		if files := form.File["thumbnail"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "image") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := "data:" + http.DetectContentType(fileBytes) + ";base64," + base64.StdEncoding.EncodeToString(fileBytes)
				reelArgs.Thumbnail = model.FileUpload{
					StrBase64: base64String,
					ByteFile:  fileBytes,
				}
			}
		}
		if files := form.File["sound"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "audio") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := base64.StdEncoding.EncodeToString(fileBytes)
				reelArgs.Sound = "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String
			}
		}
	}

	jsonData, err := json.Marshal(reelArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.UpdateReelArgs
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	err = reels.ReelHandlerService().UpdateReelForAdmin(ctx, userInfo.Sub.String(), req, apiKey, reelId)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	reelResponse, err := reels.ReelInfoService().GetReelByID(ctx, reelId, userInfo.Sub.String(), apiKey, *userInfo)

	response.SuccessResponse(ctx, http.StatusOK, reelResponse)
}

// GetReelByIDForAdmin Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [get]
func (c *ReelController) GetReelByIDForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	fmt.Println(userInfo.Sub)

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	reelID := ctx.Param("id")

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	parseUUID := userInfo.Sub.String()

	res, err := reels.ReelInfoService().GetReelByIDForUser(ctx, reelID, &parseUUID, apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// DeleteReelForAdmin godoc
// @Summary Delete a reel
// @Description Delete a reel by its ID
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [delete]
// @Param api_key query string true "Api key"
func (c *ReelController) DeleteReelForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err = reels.ReelHandlerService().DeleteReelForAdmin(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Reel was deleted successful",
		"id":      reelID,
		"status":  model.Deleted,
	})
}

// AdminLists ListReelsByAdmin godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelPaginationParams false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin [get]
func (c *ReelController) AdminLists(ctx *gin.Context) {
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

	var cursorParams model.ReelPaginationParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if cursorParams.Status == model.Liked {
		res, err := reels.ReelInfoService().GetUserLikedReels(ctx, userInfo.Sub.String(), apiKey, cursorParams, *userInfo)
		if err != nil {
			response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
			return
		}
		response.SuccessResponse(ctx, http.StatusOK, res)
		return
	}

	res, err := reels.ReelInfoService().GetReelsWithCursorForAdmin(ctx, userInfo.Sub.String(), apiKey, cursorParams, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// ApprovedReelStatus Approved the status of a reel ApprovedReelStatus godoc
// @Summary Approved reels status
// @Description Approved reel status
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.ApprovedReelStatusArgs tru "Approved reels status"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/approved-status [post]
func (c *ReelController) ApprovedReelStatus(ctx *gin.Context) {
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

	var approvedArgs model.ApprovedReelStatusArgs

	if err := ctx.ShouldBindJSON(&approvedArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelHandlerService().ApprovingReelStatusWithNotify(ctx, userInfo.Sub.String(), approvedArgs, apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// ApproveReel godoc
// @Summary Approve a reel
// @Description Approve a single reel by ID
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.ApproveReelArgs true "Approve reel args"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/approve [post]
func (c *ReelController) ApproveReel(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var approveArgs model.ApproveReelArgs

	if err := ctx.ShouldBindJSON(&approveArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	approvedArgs := model.ApprovedReelStatusArgs{
		ReelID:          approveArgs.ReelID,
		Reason:          approveArgs.Reason,
		ApprovingStatus: model.ReelApprovingStatusApproved,
	}

	reelBaseInfo, approveRecord, err := reels.ReelDashboardHandlerService().ApprovingReelStatusForDashboard(ctx, userInfo.Sub.String(), approvedArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Create log entry for approval action
	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionApproveReel,
		Email:  userInfo.Email,
		Before: map[string]interface{}{
			"reel_id": approveArgs.ReelID,
			"status":  "pending",
		},
		After: map[string]interface{}{
			"reel_id": approveArgs.ReelID,
			"status":  "approved",
			"reason":  approveArgs.Reason,
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for approve reel", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"reel":     reelBaseInfo,
		"approval": approveRecord,
	})
}

// RejectReel godoc
// @Summary Reject a reel
// @Description Reject a single reel by ID
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.RejectReelArgs true "Reject reel args"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/reject [post]
func (c *ReelController) RejectReel(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var rejectArgs model.RejectReelArgs

	if err := ctx.ShouldBindJSON(&rejectArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	approvedArgs := model.ApprovedReelStatusArgs{
		ReelID:          rejectArgs.ReelID,
		Reason:          rejectArgs.Reason,
		ApprovingStatus: model.ReelApprovingStatusRejected,
	}

	_, res, err := reels.ReelDashboardHandlerService().ApprovingReelStatusForDashboard(ctx, userInfo.Sub.String(), approvedArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	// Create log entry for rejection action
	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: model.LogActionRejectReel,
		Email:  userInfo.Email,
		Before: map[string]interface{}{
			"reel_id": rejectArgs.ReelID,
			"status":  "pending",
		},
		After: map[string]interface{}{
			"reel_id": rejectArgs.ReelID,
			"status":  "rejected",
			"reason":  rejectArgs.Reason,
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for reject reel", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// ApproveReels godoc
// @Summary Approve multiple reels
// @Description Approve multiple reels by IDs
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.ApproveReelsArgs true "Approve reels args"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/approve-batch [post]
func (c *ReelController) ApproveReels(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var approveArgs model.ApproveReelsArgs

	if err := ctx.ShouldBindJSON(&approveArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	var results []interface{}
	for _, reelID := range approveArgs.ReelIDs {
		approvedArgs := model.ApprovedReelStatusArgs{
			ReelID:          reelID.ReelID,
			Categories:      reelID.Categories,
			Reason:          approveArgs.Reason,
			ApprovingStatus: model.ReelApprovingStatusApproved,
		}

		_, res, err := reels.ReelDashboardHandlerService().ApprovingReelStatusForDashboard(ctx, userInfo.Sub.String(), approvedArgs)
		if err != nil {
			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": false,
				"error":   err.Error(),
			})
		} else {
			// Create log entry for batch approval action
			logEntry := model.Log{
				Who:    userInfo.Sub.String(),
				Email:  userInfo.Email,
				Action: model.LogActionApproveReelsBatch,
				Before: map[string]interface{}{
					"reel_id": reelID,
					"status":  "pending",
				},
				After: map[string]interface{}{
					"reel_id": reelID,
					"status":  "approved",
					"reason":  approveArgs.Reason,
				},
			}
			if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
				global.Logger.Error("Failed to create log entry for approve reels batch", zap.Error(err))
			}

			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": true,
				"data":    res,
			})
		}
	}

	response.SuccessResponse(ctx, http.StatusOK, results)
}

// RejectReels godoc
// @Summary Reject multiple reels
// @Description Reject multiple reels by IDs
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.RejectReelsArgs true "Reject reels args"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/reject-batch [post]
func (c *ReelController) RejectReels(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var rejectArgs model.RejectReelsArgs

	if err := ctx.ShouldBindJSON(&rejectArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	var results []interface{}

	for _, reelID := range rejectArgs.ReelIDs {
		approvedArgs := model.ApprovedReelStatusArgs{
			ReelID:          reelID,
			Reason:          rejectArgs.Reason,
			ApprovingStatus: model.ReelApprovingStatusRejected,
		}

		_, res, err := reels.ReelDashboardHandlerService().ApprovingReelStatusForDashboard(ctx, userInfo.Sub.String(), approvedArgs)
		if err != nil {
			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": false,
				"error":   err.Error(),
			})
		} else {
			// Create log entry for batch rejection action
			logEntry := model.Log{
				Who:    userInfo.Sub.String(),
				Email:  userInfo.Email,
				Action: model.LogActionRejectReelsBatch,
				Before: map[string]interface{}{
					"reel_id": reelID,
					"status":  "pending",
				},
				After: map[string]interface{}{
					"reel_id": reelID,
					"status":  "rejected",
					"reason":  rejectArgs.Reason,
				},
			}
			if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
				global.Logger.Error("Failed to create log entry for reject reels batch", zap.Error(err))
			}

			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": true,
				"data":    res,
			})
		}
	}

	response.SuccessResponse(ctx, http.StatusOK, results)
}

// PublishReelsStatus godoc
// @Summary Update reels status
// @Description Update multiple reels status field (published, draft, private, etc.)
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.UpdateReelsStatusArgs true "Update reels status args"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/publish-batch [post]
func (c *ReelController) PublishReelsStatus(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var updateArgs model.UpdateReelsStatusArgs

	if err := ctx.ShouldBindJSON(&updateArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	var results []interface{}
	for _, reelID := range updateArgs.ReelIDs {
		err := reels.ReelHandlerService().UpdateReelsStatus(ctx, *userInfo, []string{reelID}, model.Published)
		if err != nil {
			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": false,
				"error":   err.Error(),
			})
		} else {
			results = append(results, map[string]interface{}{
				"reel_id": reelID,
				"success": true,
				"status":  model.Published,
			})
		}
	}

	response.SuccessResponse(ctx, http.StatusOK, results)
}

// ListCommentsByReelID Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string true "Api key"
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of comments to fetch (default: 10, max: 50)"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id}/comments [get]
func (c *ReelController) ListCommentsByReelID(ctx *gin.Context) {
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

	cursor := ctx.Query("cursor")
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	reelID := ctx.Param("id")

	res, err := reels.ReelInfoService().ListCommentsByReelID(ctx, reelID, limit, &cursor, apiKey, userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetReelByID Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [get]
func (c *ReelController) GetReelByID(ctx *gin.Context) {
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

	reelID := ctx.Param("id")

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	parseUUID := userInfo.Sub.String()

	res, err := reels.ReelInfoService().GetReelByIDForUser(ctx, reelID, &parseUUID, apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// Lists ListActivities godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels [get]
func (c *ReelController) Lists(ctx *gin.Context) {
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

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	_, applicationInfo, _ := application.ApplicationInfo().GetApplicationByKey(ctx, apiKey)

	if !applicationInfo.IsGetAllReels {
		defaultTag := fmt.Sprintf("#%s", applicationInfo.Slug)
		cursorParams.Tags = append(cursorParams.Tags, defaultTag)
	}

	if applicationInfo.SortReels != "" {
		cursorParams.Sort = &applicationInfo.SortReels
	}

	userID := userInfo.Sub.String()
	var res *model.ReelCursorResponse
	if userInfo.Sub != uuid.Nil {
		res, err = reels.ReelInfoService().GetReelsWithCursorForUser(ctx, &userID, apiKey, cursorParams, userInfo)
	} else {
		res, err = reels.ReelInfoService().GetReelsWithCursorForUser(ctx, nil, apiKey, cursorParams, nil)
	}
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}
	res.NumberOfItems = len(res.Reels)

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// MyVideos ListActivities godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/my-reels [get]
func (c *ReelController) MyVideos(ctx *gin.Context) {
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

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if cursorParams.Status == model.Liked {
		res, err := reels.ReelInfoService().GetUserLikedReels(ctx, userInfo.Sub.String(), apiKey, cursorParams, *userInfo)
		if err != nil {
			response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
			return
		}
		response.SuccessResponse(ctx, http.StatusOK, res)
		return
	}

	res, err := reels.ReelInfoService().GetMyReelsWithCursor(ctx, userInfo.Sub.String(), apiKey, cursorParams, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// CreateReel CreatePost godoc
// @Summary Create a new reel
// @Description Create a new reel with the provided content and media files
// @Tags User - Reels
// @Accept multipart/form-data
// @Produce json
// @Security bearerToken
// @Param content formData string false "Reel content"
// @Param title formData string true "Reel title"
// @Param media formData file false "Media files"
// @Param thumbnail formData file false "Thumbnail files"
// @Param sound formData file false "Sound file"
// @Param info formData string false "Additional info"
// @Param value formData string false "Value"
// @Param description formData string false "Description"
// @Param tags formData []string false "Video tags (1-5 tags, each 2-30 characters, unique)" collectionFormat(multi) minItems(1) maxItems(4) minLength(2) maxLength(30) uniqueItems(true)
// @Param status formData string false "Status" Enums(published, draft, private, archived) default(published)
// @Param participants formData []string false "Participants" collectionFormat(multi)
// @Param is_allow_comment formData bool false "Allow comments" default(true)
// @Param scheduled_at formData string false "Scheduled at (RFC3339 format)"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels [post]
func (c *ReelController) CreateReel(ctx *gin.Context) {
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

	rawRequest := map[string]interface{}{
		"Content":        ctx.PostForm("content"),
		"Title":          ctx.PostForm("title"),
		"Info":           ctx.PostForm("info"),
		"Value":          ctx.PostForm("value"),
		"Description":    ctx.PostForm("description"),
		"ScheduledAt":    ctx.PostForm("scheduled_at"),
		"Tags":           ctx.PostFormArray("tags"),
		"Status":         model.ReelStatus(ctx.DefaultPostForm("status", "published")),
		"Participants":   ctx.PostFormArray("participants"),
		"IsAllowComment": ctx.PostForm("is_allow_comment") != "false",
	}

	if scheduledAt, exists := rawRequest["scheduled_at"]; exists && scheduledAt == "" {
		delete(rawRequest, "scheduled_at")
	}

	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}
	reader := bytes.NewReader(jsonRawData)
	ctx.Request.Body = io.NopCloser(reader)

	var reelArgs model.CreateReelArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if reelArgs.ScheduledAt != nil {
		parsedTime := *reelArgs.ScheduledAt
		t, err := time.Parse(time.RFC3339, parsedTime.String())
		if err != nil {
			fmt.Println("Error parsing time:", err)
			return
		}
		reelArgs.ScheduledAt = &t
	}

	if form, err := ctx.MultipartForm(); err == nil {
		if files := form.File["media"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "video") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)

			reelArgs.Media = append(reelArgs.Media, model.FileUpload{
				StrBase64: "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String,
				ByteFile:  fileBytes,
				Filename:  &file.Filename,
			})
		}
		if files := form.File["thumbnail"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "image") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)
			reelArgs.Thumbnail = model.FileUpload{
				StrBase64: "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String,
				ByteFile:  fileBytes,
			}
		}
		if files := form.File["sound"]; len(files) > 0 {
			file := files[0]

			if !utils.IsValidFileType(file.Filename, "audio") {
				response.ErrorResponse(ctx, response.InvalidRequest,
					fmt.Sprintf("Invalid media file type. Allowed types"))
				return
			}

			src, err := file.Open()
			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
				return
			}

			fileBytes, err := io.ReadAll(src)
			if closeErr := src.Close(); closeErr != nil {
				fmt.Printf("Warning: failed to close file: %v\n", closeErr)
			}

			if err != nil {
				response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
				return
			}

			base64String := base64.StdEncoding.EncodeToString(fileBytes)
			reelArgs.Sound = "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String
		}
	}

	jsonData, err := json.Marshal(reelArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.CreateReelArgs
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	newReal, err := reels.ReelHandlerService().CreateReel(ctx, *userInfo, req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReal)
}

// UpdateReel godoc
// @Summary Update a reel
// @Description Update a post with the provided content
// @Tags User - Reels
// @Accept multipart/form-data
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param content formData string true "Reel content"
// @Param title formData string true "Reel title"
// @Param media formData file false "Media files"
// @Param thumbnail formData file false "Thumbnail file"
// @Param sound formData file false "Sound file"
// @Param info formData string false "Additional info"
// @Param value formData string false "Value"
// @Param description formData string false "Description"
// @Param status formData string false "Status" Enums(published, draft, private, archived) default(published)
// @Param tags formData []string false "Video tags (1-5 tags, each 2-30 characters, unique)" collectionFormat(multi) minItems(1) maxItems(5) minLength(2) maxLength(30) uniqueItems(true)
// @Param is_allow_comment formData bool false "Allow comments" default(true)
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [put]
// @Param api_key query string true "Api key"
func (c *ReelController) UpdateReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelId := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	rawRequest := map[string]interface{}{}

	if ctx.PostForm("content") != "" {
		rawRequest["Content"] = ctx.PostForm("content")
	}
	if ctx.PostForm("title") != "" {
		rawRequest["Title"] = ctx.PostForm("title")
	}
	if ctx.PostForm("Value") != "" {
		rawRequest["Value"] = ctx.PostForm("Value")
	}
	if ctx.PostForm("description") != "" {
		rawRequest["Description"] = ctx.PostForm("description")
	}
	if ctx.PostForm("is_allow_comment") != "" {
		rawRequest["IsAllowComment"] = ctx.PostForm("is_allow_comment")
	}
	if ctx.PostForm("tags") != "" {
		rawRequest["Tags"] = ctx.PostForm("tags")
	}
	if ctx.PostForm("status") != "" {
		rawRequest["Status"] = ctx.PostForm("status")
	}

	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}
	reader := bytes.NewReader(jsonRawData)
	ctx.Request.Body = io.NopCloser(reader)

	var reelArgs model.UpdateReelArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if form, err := ctx.MultipartForm(); err == nil {
		if files := form.File["media"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "video") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := base64.StdEncoding.EncodeToString(fileBytes)

				reelArgs.Media = append(reelArgs.Media, "data:"+http.DetectContentType(fileBytes)+";base64,"+base64String)
			}
		}
		if files := form.File["thumbnail"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "image") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := base64.StdEncoding.EncodeToString(fileBytes)
				reelArgs.Thumbnail = model.FileUpload{
					StrBase64: "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String,
					ByteFile:  fileBytes,
				}
			}
		}
		if files := form.File["sound"]; len(files) > 0 {
			for _, file := range files {
				if !utils.IsValidFileType(file.Filename, "audio") {
					response.ErrorResponse(ctx, response.InvalidRequest,
						fmt.Sprintf("Invalid media file type. Allowed types"))
					return
				}

				src, err := file.Open()
				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to process file")
					return
				}

				fileBytes, err := io.ReadAll(src)
				if closeErr := src.Close(); closeErr != nil {
					fmt.Printf("Warning: failed to close file: %v\n", closeErr)
				}

				if err != nil {
					response.ErrorResponse(ctx, response.InternalServerError, "Failed to read file")
					return
				}

				base64String := base64.StdEncoding.EncodeToString(fileBytes)
				reelArgs.Sound = "data:" + http.DetectContentType(fileBytes) + ";base64," + base64String
			}
		}
	}

	jsonData, err := json.Marshal(reelArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.UpdateReelArgs
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	err = reels.ReelHandlerService().UpdateReelForUser(ctx, userInfo.Sub.String(), req, apiKey, reelId)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	reelResponse, err := reels.ReelInfoService().GetReelByID(ctx, reelId, userInfo.Sub.String(), apiKey, *userInfo)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelResponse)
}

// GetUserLikedReels godoc
// @Summary Get user's liked reels
// @Description Get list of reels that the current user has liked (supports both cursor and page-based pagination)
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for cursor-based pagination (mutually exclusive with page parameters)"
// @Param limit query int false "Number of reels to fetch for cursor-based pagination (default: 10, max: 100)"
// @Param page query int false "Page number for page-based pagination (default: 1)" minimum(1) default(1)
// @Param page_size query int false "Number of reels per page for page-based pagination (default: 10, max: 100)" minimum(1) maximum(100) default(10)
// @Param api_key query string true "Api key"
// @Success 200 {object} model.ReelCursorResponse "When using cursor-based pagination"
// @Success 200 {object} model.ReelPaginationResponse "When using page-based pagination"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /accounts/ratings [get]
func (c *ReelController) GetUserLikedReels(ctx *gin.Context) {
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

	if limit := ctx.Query("limit"); limit != "" {
		var cursorParams model.ReelCursorParams
		if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
			response.ErrorResponse(ctx, response.BadRequest, err.Error())
			return
		}

		if cursorParams.Limit == nil {
			defaultLimit := 10
			cursorParams.Limit = &defaultLimit
		}

		res, err := reels.ReelInfoService().GetUserLikedReels(
			ctx,
			userInfo.Sub.String(),
			apiKey,
			cursorParams,
			*userInfo,
		)
		if err != nil {
			response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
			return
		}
		response.SuccessResponse(ctx, http.StatusOK, res)
		return
	}

	var pageParams model.ReelPaginationParams
	if err := ctx.ShouldBindQuery(&pageParams); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	if pageParams.Page == nil || *pageParams.Page < 1 {
		defaultPage := 1
		pageParams.Page = &defaultPage
	}
	if pageParams.PageSize == nil || *pageParams.PageSize < 1 {
		defaultPageSize := 10
		pageParams.PageSize = &defaultPageSize
	}

	res, err := reels.ReelInfoService().GetUserLikedReels(
		ctx,
		userInfo.Sub.String(),
		apiKey,
		pageParams,
		*userInfo,
	)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// DeleteReel godoc
// @Summary Delete a reel
// @Description Delete a reel by its ID
// @Tags User - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [delete]
// @Param api_key query string true "Api key"
func (c *ReelController) DeleteReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err = reels.ReelHandlerService().DeleteReel(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Reel was deleted successful",
		"id":      reelID,
		"status":  model.Deleted,
	})
}

// ReelsByID godoc
// @Summary Get reels by IDs
// @Description Retrieve multiple reels by their IDs using Bearer security
// @Tags Dashboard - Reel
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string false "Api key"
// @Param approving_status query string false "Approving status"
// @Success 200 {object} response.ResponseData{data=model.ReelResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/{id} [get]
func (c *ReelController) ReelsByID(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	reelID := ctx.Param("id")

	apiKey := ctx.Query("api_key")
	approvingStatus := ctx.Query("approving_status")
	uid := userInfo.Sub.String()
	reelsResponse, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, reelID, &uid, apiKey, &approvingStatus)
	if reelsResponse == nil || reelsResponse.Media == nil || len(reelsResponse.Media) == 0 {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InternalServerError, fmt.Sprintf("Reel not found with approving: %s - %s", reelID, approvingStatus))
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelsResponse)
}

// ReelsByIDs godoc
// @Summary Get reels by IDs
// @Description Retrieve multiple reels by their IDs using BasicAuth security
// @Tags Admin - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param ids body []string true "Array of reel IDs"
// @Success 200 {object} response.ResponseData{data=[]model.ReelResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/by-ids [post]
func (c *ReelController) ReelsByIDs(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req struct {
		IDs []string `json:"ids" binding:"required,min=1"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid request body: "+err.Error())
		return
	}

	if len(req.IDs) == 0 {
		response.ErrorResponse(ctx, response.BadRequest, "At least one reel ID is required")
		return
	}

	for _, id := range req.IDs {
		if id == "" {
			response.ErrorResponse(ctx, response.BadRequest, "Reel IDs cannot be empty")
			return
		}
	}

	reelsResponse := reels.ReelInfoService().ReelsByIDs(ctx, req.IDs)
	if reelsResponse == nil {
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to retrieve reels")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelsResponse)
}

// CreateArticleForDashboard CreateArticle godoc
// @Summary Create a new article reel
// @Description Create a new article reel with image media (creates pending record for approval)
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param api_key query string true "Api key"
// @Param body body model.CreateReelForDashboardArgs true "Create Article Reel For dashboard"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/article [post]
// @Security bearerToken
func (c *ReelController) CreateArticleForDashboard(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var reelArgs model.CreateReelForDashboardArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if reelArgs.Types != nil && *reelArgs.Types != model.PostArticleType {
		response.ErrorResponse(ctx, response.BadRequest, "This endpoint only accepts article type reels")
		return
	}

	newReel, err := reels.ReelDashboardHandlerService().CreateArticle(ctx, *userInfo, reelArgs, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReel)
}

// ApprovingArticleStatusForDashboard ApproveArticle godoc
// @Summary Approve or reject an article reel
// @Description Approve or reject an article reel (uploads images to R2 when approved)
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.ApprovedReelStatusArgs true "Approve article reel status"
// @Success 200 {object} response.ResponseData{data=model.ReelBaseInfo}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/article/approve [post]
// @Security bearerToken
func (c *ReelController) ApprovingArticleStatusForDashboard(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var approvedArgs model.ApprovedReelStatusArgs

	if err := ctx.ShouldBindJSON(&approvedArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	approvedArgs.ApprovingStatus = model.ReelApprovingStatusApproved

	reelBaseInfo, approveRecord, err := reels.ReelDashboardHandlerService().ApprovingArticleStatusForDashboard(ctx, userInfo.Sub.String(), approvedArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Email:  userInfo.Email,
		Action: model.LogActionApproveReelsBatch,
		Before: map[string]interface{}{
			"reel_id": approvedArgs.ReelID,
			"status":  "pending",
		},
		After: map[string]interface{}{
			"reel_id": approvedArgs.ReelID,
			"status":  approvedArgs.ApprovingStatus,
			"reason":  approvedArgs.Reason,
		},
	}
	if err := logs.LogService().CreateLog(ctx, logEntry); err != nil {
		global.Logger.Error("Failed to create log entry for article approval", zap.Error(err))
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"reel":     reelBaseInfo,
		"approval": approveRecord,
	})
}

// GetApprovingStatusTypes godoc
// @Summary Get approving status types
// @Description Get list of approving status types with name and slug
// @Tags Dashboard - Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Success 200 {object} response.ResponseData{data=[]model.ApprovingStatusType}
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/approving-status-types [get]
func (c *ReelController) GetApprovingStatusTypes(ctx *gin.Context) {
	statusCode, statusList, err := application.StatusService().GetStatusList(ctx, &types.GetStatusParams{})
	if err != nil {
		global.Logger.Error("Failed to get status list from CMS", zap.Error(err))
		response.ErrorResponse(ctx, statusCode, err.Error())
		return
	}

	statusTypes := make([]model.ApprovingStatusType, len(statusList))
	for i, status := range statusList {
		statusTypes[i] = model.ApprovingStatusType{
			Name: status.Name,
			Slug: status.Slug,
		}
	}

	response.SuccessResponse(ctx, http.StatusOK, statusTypes)
}

// GetReelMappedInfo godoc
// @Summary Get mapped reel information
// @Description Map ReelBaseInfo to specific fields (creator_id, upload_time, duration_ms, category, tags, language, sound_id, thumbnail_url, is_trending)
// @Tags Reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param approving_status query string false "(Reel approving status)"
// @Success 200 {object} response.ResponseData{data=model.ReelMappedInfo}
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard{id}/media [get]
func (c *ReelController) GetReelMappedInfo(ctx *gin.Context) {
	reelID := ctx.Param("id")
	if reelID == "" {
		response.ErrorResponse(ctx, response.InvalidRequest, "Reel ID is required")
		return
	}

	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.Unauthorized, "User not found")
		return
	}

	approvingStatus := ctx.Query("approving_status")
	userID := userInfo.Sub.String()

	reel, err := reels.ReelDashboardInfoService().GetReelByIDForDashboard(ctx, reelID, &userID, "", &approvingStatus)
	if err != nil {
		global.Logger.Error("Failed to get reel", zap.String("reel_id", reelID), zap.Error(err))
		response.ErrorResponse(ctx, response.NotFound, "Reel not found")
		return
	}

	reelsMapper := mapper.NewReelsMapper()
	mappedInfo := reelsMapper.MapReelBaseInfoToMappedInfo(*reel, reel.IsTrending)

	response.SuccessResponse(ctx, http.StatusOK, mappedInfo)
}
