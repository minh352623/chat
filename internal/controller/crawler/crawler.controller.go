package crawler

import (
	"ecom/internal/model"
	"ecom/internal/service/crawler"
	"ecom/pkg/response"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var Crawler = new(CrawlerController)

type CrawlerController struct{}

func NewCrawlerController() *CrawlerController {
	return &CrawlerController{}
}

// GetVideos godoc
// @Summary Get videos from crawler
// @Description Fetch list of videos from the crawler API with pagination and sorting
// @Tags Admin - Crawler
// @Accept json
// @Produce json
// @Param limit query int false "Number of videos to fetch (default: 50, max: 100)" minimum(1) maximum(100)
// @Param sort_by query string false "Sort field" Enums(created_at, published_at) default(created_at)
// @Param sort_order query string false "Sort order" Enums(asc, desc) default(desc)
// @Param page query int false "Page number (default: 1)" minimum(1)
// @Param page_size query int false "Page size (default: 50, max: 100)" minimum(1) maximum(100)
// @Param search query string false "Search query"
// @Success 200 {object} model.CrawlerVideosResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /crawler/videos [get]
func (c *CrawlerController) GetVideos(ctx *gin.Context) {
	var params model.CrawlerVideoParams

	// Bind and validate query parameters
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	// Call service to fetch videos
	result, err := crawler.CrawlerService().GetVideos(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to fetch videos: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// MarkVideoAsReviewed godoc
// @Summary Mark video as reviewed/previewed
// @Description Mark a video as previewed (reviewed) in the crawler system
// @Tags Admin - Crawler
// @Accept json
// @Produce json
// @Param video_id path int true "Video ID"
// @Param request body model.MarkVideoPreviewRequest true "Mark preview request"
// @Success 200 {object} model.MarkVideoPreviewResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /crawler/videos/{video_id}/preview [patch]
func (c *CrawlerController) MarkVideoAsReviewed(ctx *gin.Context) {
	// Get video ID from path parameter
	videoIDStr := ctx.Param("video_id")
	var videoID int
	if _, err := fmt.Sscanf(videoIDStr, "%d", &videoID); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid video ID")
		return
	}

	// Bind and validate request body
	var req model.MarkVideoPreviewRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	// Ensure video_id in request body matches path parameter
	if req.VideoID != videoID {
		response.ErrorResponse(ctx, response.BadRequest, "Video ID mismatch between path and body")
		return
	}

	// Call service to mark video as reviewed
	result, err := crawler.CrawlerService().MarkVideoAsReviewed(ctx, videoID, req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to mark video as reviewed: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// MarkVideoAsApproved godoc
// @Summary Mark video as approved
// @Description Mark a video as approved in the crawler system
// @Tags Admin - Crawler
// @Accept json
// @Produce json
// @Param video_id path int true "Video ID"
// @Param request body model.MarkVideoApprovedRequest true "Mark approval request"
// @Success 200 {object} model.MarkVideoApprovedResponse
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /crawler/videos/{video_id}/approved [put]
func (c *CrawlerController) MarkVideoAsApproved(ctx *gin.Context) {
	// Get video ID from path parameter
	videoIDStr := ctx.Param("video_id")
	var videoID int
	if _, err := fmt.Sscanf(videoIDStr, "%d", &videoID); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid video ID")
		return
	}

	// Bind and validate request body
	var req model.MarkVideoApprovedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	// Call service to mark video as approved
	result, err := crawler.CrawlerService().MarkVideoAsApproved(ctx, videoID, req)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to mark video as approved: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetVideo godoc
// @Summary Get video detailed information
// @Description Fetch detailed information for a specific video from the crawler API
// @Tags Admin - Crawler
// @Accept json
// @Produce json
// @Param video_id path int true "Video ID"
// @Success 200 {object} model.CrawledVideo
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /crawler/videos/{video_id} [get]
func (c *CrawlerController) GetVideo(ctx *gin.Context) {
	// Get video ID from path parameter
	videoIDStr := ctx.Param("video_id")
	var videoID int
	if _, err := fmt.Sscanf(videoIDStr, "%d", &videoID); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, "Invalid video ID")
		return
	}

	// Call service to fetch video
	result, err := crawler.CrawlerService().GetVideo(ctx, videoID)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, "Failed to fetch video: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
