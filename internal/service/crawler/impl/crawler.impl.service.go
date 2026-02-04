package impl

import (
	"bytes"
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

type CrawlerService struct {
	baseURL    string
	httpClient *http.Client
	reelRepo   repo.IReelRepository
}

// NewCrawlerService creates a new crawler service instance
func NewCrawlerService(reelRepo repo.IReelRepository) *CrawlerService {
	return &CrawlerService{
		baseURL: global.Config.Crawler.BaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		reelRepo: reelRepo,
	}
}

// GetVideos fetches videos from the crawler API
func (s *CrawlerService) GetVideos(ctx context.Context, params model.CrawlerVideoParams) (*model.CrawlerVideosResponse, error) {
	pendingCrawlerIDs, err := s.reelRepo.GetUniqueCrawlerIDsFromPendingReels(ctx)
	if err != nil {
		global.Logger.Error("Failed to get unique crawler IDs from pending reels", zap.Error(err))
		pendingCrawlerIDs = []string{}
	}

	// Set default values
	if params.Limit == 0 {
		params.Limit = 50
	}
	if params.SortBy == "" {
		params.SortBy = "created_at"
	}
	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}
	if params.Page == 0 {
		params.Page = 1
	}
	if params.PageSize == 0 {
		params.PageSize = 50
	}
	isPreviewed := false
	if params.IsPreviewed {
		isPreviewed = true
	}

	// Build URL with query parameters
	q := url.Values{}

	q.Set("limit", fmt.Sprintf("%d", params.Limit))
	q.Set("sort_by", params.SortBy)
	q.Set("sort_order", params.SortOrder)
	q.Set("approved", fmt.Sprintf("%t", false))
	q.Set("page", fmt.Sprintf("%d", params.Page))
	q.Set("page_size", fmt.Sprintf("%d", params.PageSize))
	q.Set("is_previewed", fmt.Sprintf("%t", isPreviewed))

	if params.Search != "" {
		q.Set("search", params.Search)
	}

	requestURL := fmt.Sprintf("%s/api/videos?%s", s.baseURL, q.Encode())

	global.Logger.Info("Fetching videos from crawler API",
		zap.String("url", requestURL),
		zap.Int("limit", params.Limit),
		zap.String("sort_by", params.SortBy),
		zap.String("sort_order", params.SortOrder),
		zap.Int("page", params.Page),
		zap.Int("page_size", params.PageSize),
		zap.Int("excluded_pending_count", len(pendingCrawlerIDs)),
	)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch videos: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		global.Logger.Error("Unexpected status code from crawler API",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		global.Logger.Error("Failed to read response body", zap.Error(err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response which matches the external API format
	var apiResponse struct {
		Total  int                  `json:"total"`
		Videos []model.CrawledVideo `json:"videos"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		global.Logger.Error("Failed to parse JSON response",
			zap.Error(err),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	pendingCrawlerIDMap := make(map[string]bool)
	for _, crawlerID := range pendingCrawlerIDs {
		pendingCrawlerIDMap[crawlerID] = true
	}

	for i := range apiResponse.Videos {
		if pendingCrawlerIDMap[apiResponse.Videos[i].VideoID] {
			apiResponse.Videos[i].IsCreated = true
		}
	}

	// Calculate total pages
	totalPages := 0
	if params.PageSize > 0 {
		totalPages = (apiResponse.Total + params.PageSize - 1) / params.PageSize
	}

	// Construct the internal response object
	response := model.CrawlerVideosResponse{
		Pagination: model.Pagination{
			Page:      params.Page,
			PageSize:  params.PageSize,
			Total:     apiResponse.Total,
			TotalPage: totalPages,
		},
		Videos: apiResponse.Videos,
	}

	global.Logger.Info("Successfully fetched videos from crawler API",
		zap.Int("total", response.Pagination.Total),
		zap.Int("total_page", response.Pagination.TotalPage),
		zap.Int("videos_count", len(response.Videos)),
	)

	return &response, nil
}

// GetVideo fetches a single video detail from the crawler API
func (s *CrawlerService) GetVideo(ctx context.Context, videoID int) (*model.CrawledVideo, error) {
	// Build URL
	url := fmt.Sprintf("%s/api/videos/%d", s.baseURL, videoID)

	global.Logger.Info("Fetching video detail from crawler API",
		zap.String("url", url),
		zap.Int("video_id", videoID),
	)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch video: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		global.Logger.Error("Unexpected status code from crawler API",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		global.Logger.Error("Failed to read response body", zap.Error(err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response
	var video model.CrawledVideo
	if err := json.Unmarshal(body, &video); err != nil {
		global.Logger.Error("Failed to parse JSON response",
			zap.Error(err),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	global.Logger.Info("Successfully fetched video detail",
		zap.Int("id", video.ID),
		zap.String("video_id", video.VideoID),
	)

	return &video, nil
}

// MarkVideoAsReviewed marks a video as previewed/reviewed
func (s *CrawlerService) MarkVideoAsReviewed(ctx context.Context, videoID int, req model.MarkVideoPreviewRequest) (*model.MarkVideoPreviewResponse, error) {
	// Build URL
	url := fmt.Sprintf("%s/api/videos/%d/preview", s.baseURL, videoID)

	global.Logger.Info("Marking video as reviewed",
		zap.String("url", url),
		zap.Int("video_id", videoID),
		zap.Bool("is_previewed", req.IsPreviewed),
	)

	// Marshal request body
	jsonData, err := json.Marshal(req)
	if err != nil {
		global.Logger.Error("Failed to marshal request body", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request with context
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewBuffer(jsonData))
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to mark video as reviewed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		global.Logger.Error("Unexpected status code from crawler API",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		global.Logger.Error("Failed to read response body", zap.Error(err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response
	var response model.MarkVideoPreviewResponse
	if err := json.Unmarshal(body, &response); err != nil {
		global.Logger.Error("Failed to parse JSON response",
			zap.Error(err),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	global.Logger.Info("Successfully marked video as reviewed",
		zap.Int("video_id", response.VideoID),
		zap.Bool("is_previewed", response.IsPreviewed),
	)

	return &response, nil
}

// MarkVideoAsApproved marks a video as approved
func (s *CrawlerService) MarkVideoAsApproved(ctx context.Context, videoID int, req model.MarkVideoApprovedRequest) (*model.MarkVideoApprovedResponse, error) {
	// Build URL
	url := fmt.Sprintf("%s/api/videos/%d/approved", s.baseURL, videoID)

	global.Logger.Info("Marking video as approved",
		zap.String("url", url),
		zap.Int("video_id", videoID),
		zap.Bool("approved", req.Approved),
	)

	// Marshal request body
	jsonData, err := json.Marshal(req)
	if err != nil {
		global.Logger.Error("Failed to marshal request body", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request with context
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to mark video as approved: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		global.Logger.Error("Unexpected status code from crawler API",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		global.Logger.Error("Failed to read response body", zap.Error(err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response
	var response model.MarkVideoApprovedResponse
	if err := json.Unmarshal(body, &response); err != nil {
		global.Logger.Error("Failed to parse JSON response",
			zap.Error(err),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	global.Logger.Info("Successfully marked video as approved",
		zap.String("video_id", response.VideoID),
		zap.Bool("approved", response.Approved),
	)

	return &response, nil
}

// CountVideos counts all videos with the same filter logic as GetVideos but returns only the count
func (s *CrawlerService) CountVideos(ctx context.Context, params model.CrawlerVideoParams) (int, error) {
	pendingCrawlerIDs, err := s.reelRepo.GetUniqueCrawlerIDsFromPendingReels(ctx)
	if err != nil {
		global.Logger.Error("Failed to get unique crawler IDs from pending reels", zap.Error(err))
		pendingCrawlerIDs = []string{}
	}

	isPreviewed := false
	if params.IsPreviewed {
		isPreviewed = true
	}

	q := url.Values{}

	q.Set("limit", "1")

	filterIdx := 0
	q.Set(fmt.Sprintf("filter[_and][%d][is_previewed][_eq]", filterIdx), fmt.Sprintf("%t", isPreviewed))
	filterIdx++

	if params.Search != "" {
		q.Set("search", params.Search)
	}

	if len(pendingCrawlerIDs) > 0 {
		q.Set(fmt.Sprintf("filter[_and][%d][video_id][_nin]", filterIdx), strings.Join(pendingCrawlerIDs, ","))
		filterIdx++
	}

	requestURL := fmt.Sprintf("%s/api/videos?%s", s.baseURL, q.Encode())

	global.Logger.Info("Counting videos from crawler API",
		zap.String("url", requestURL),
		zap.Bool("is_previewed", isPreviewed),
		zap.String("search", params.Search),
		zap.Int("excluded_pending_count", len(pendingCrawlerIDs)),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		global.Logger.Error("Failed to create HTTP request", zap.Error(err))
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		global.Logger.Error("Failed to execute HTTP request", zap.Error(err))
		return 0, fmt.Errorf("failed to fetch videos count: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		global.Logger.Error("Unexpected status code from crawler API",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return 0, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		global.Logger.Error("Failed to read response body", zap.Error(err))
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResponse struct {
		Total int `json:"total"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		global.Logger.Error("Failed to parse JSON response",
			zap.Error(err),
			zap.String("response_body", string(body)),
		)
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	global.Logger.Info("Successfully counted videos from crawler API",
		zap.Int("total", apiResponse.Total),
	)

	return apiResponse.Total, nil
}
