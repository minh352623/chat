package model

import "time"

// CrawledVideo represents a single video from the crawler API
type CrawledVideo struct {
	ID               int              `json:"id"`
	VideoID          string           `json:"video_id"`
	Platform         string           `json:"platform"`
	OriginalURL      string           `json:"original_url"`
	StorageURL       string           `json:"storage_url"`
	ThumbnailURL     string           `json:"thumbnail_url"`
	IsPreviewed      bool             `json:"is_previewed"`
	Approved         bool             `json:"approved"`
	IsCreated        bool             `json:"is_created"`
	DownloadStatus   string           `json:"download_status"`
	DownloadError    *string          `json:"download_error"`
	DownloadAttempts int              `json:"download_attempts"`
	IsPublished      bool             `json:"is_published"`
	PublishedAt      *time.Time       `json:"published_at"`
	PublishMetadata  *PublishMetadata `json:"publish_metadata"`
	PublishError     *string          `json:"publish_error"`
	PublishAttempts  int              `json:"publish_attempts"`
	VideoMetadata    VideoMetadata    `json:"video_metadata"`
	CreatedAt        time.Time        `json:"created_at"`
}

// PublishMetadata represents the metadata from publishing to PeerTube
type PublishMetadata struct {
	Code      int         `json:"code"`
	Timestamp int64       `json:"timestamp"`
	Message   string      `json:"message"`
	Data      PublishData `json:"data"`
	Success   bool        `json:"success"`
}

// PublishData represents the published video data
type PublishData struct {
	ID                  string      `json:"id"`
	Title               string      `json:"title"`
	Type                string      `json:"type"`
	Description         string      `json:"description"`
	OwnerID             string      `json:"owner_id"`
	Content             string      `json:"content"`
	Media               []MediaItem `json:"media"`
	Thumbnail           MediaItem   `json:"thumbnail"`
	Tags                []string    `json:"tags"`
	Status              string      `json:"status"`
	ApprovingStatus     string      `json:"approving_status"`
	Participants        interface{} `json:"participants"`
	IsAllowComment      bool        `json:"is_allow_comment"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
	UpdatedBy           *string     `json:"updated_by"`
	ScheduledAt         *time.Time  `json:"scheduled_at"`
	NotificationStatus  string      `json:"notification_status"`
	Owner               interface{} `json:"owner"`
	Likes               int         `json:"likes"`
	Dislikes            int         `json:"dislikes"`
	Views               int         `json:"views"`
	TotalUnreadComments int         `json:"total_unread_comments"`
	TotalComments       int         `json:"total_comments"`
	OldestUnreadComment int         `json:"oldest_unread_comment"`
	Liked               bool        `json:"liked"`
}

// MediaItem represents media information
type MediaItem struct {
	Type        string `json:"type"`
	URL         string `json:"url"`
	Duration    *int   `json:"duration"`
	Poster      string `json:"poster"`
	DownloadURL string `json:"download_url"`
}

// VideoMetadata represents the original video metadata
type VideoMetadata struct {
	Description  string   `json:"description"`
	Title        string   `json:"title"`
	Duration     int      `json:"duration"`
	Uploader     string   `json:"uploader"`
	ChannelURL   string   `json:"channel_url"`
	PlaylistID   *string  `json:"playlist_id"`
	PlaylistName *string  `json:"playlist_name"`
	Artists      []string `json:"artists"`
}
type Pagination struct {
	Page      int `json:"page"`
	PageSize  int `json:"page_size"`
	Total     int `json:"total"`
	TotalPage int `json:"total_page"`
}

// CrawlerVideosResponse represents the API response
type CrawlerVideosResponse struct {
	Pagination Pagination     `json:"pagination"`
	Videos     []CrawledVideo `json:"videos"`
}

// CrawlerVideoParams represents query parameters for fetching videos
type CrawlerVideoParams struct {
	Limit       int       `form:"limit" binding:"omitempty,min=1,max=100"`
	SortBy      string    `form:"sort_by" binding:"omitempty,oneof=created_at published_at"`
	SortOrder   string    `form:"sort_order" binding:"omitempty,oneof=asc desc"`
	Page        int       `form:"page" binding:"omitempty,min=1"`
	PageSize    int       `form:"page_size" binding:"omitempty,min=1,max=100"`
	Search      string    `form:"search" binding:"omitempty"`
	IsPreviewed *bool     `form:"is_previewed" binding:"omitempty"`
	Playlist    *[]string `form:"playlist" binding:"omitempty"`
	IsAll       *bool     `form:"is_all" binding:"omitempty"`
}

// MarkVideoPreviewRequest represents request to mark video as previewed/reviewed
type MarkVideoPreviewRequest struct {
	Message     string `json:"message" binding:"required"`
	VideoID     int    `json:"video_id" binding:"required"`
	IsPreviewed bool   `json:"is_previewed" binding:"required"`
}

// MarkVideoPreviewResponse represents response from marking video as previewed
type MarkVideoPreviewResponse struct {
	Message     string `json:"message"`
	VideoID     int    `json:"video_id"`
	IsPreviewed bool   `json:"is_previewed"`
}

// MarkVideoApprovedRequest represents request to mark video as approved
type MarkVideoApprovedRequest struct {
	Approved bool `json:"approved" binding:"required"`
}

// MarkVideoApprovedResponse represents response from marking video as approved
type MarkVideoApprovedResponse struct {
	Message  string `json:"message"`
	VideoID  string `json:"video_id"`
	Approved bool   `json:"approved"`
}
