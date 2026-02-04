package crawler

import (
	"context"
	"ecom/internal/model"
)

type ICrawlerService interface {
	// GetVideos fetches videos from the crawler API with pagination and sorting
	GetVideos(ctx context.Context, params model.CrawlerVideoParams) (*model.CrawlerVideosResponse, error)

	// MarkVideoAsReviewed marks a video as previewed/reviewed
	MarkVideoAsReviewed(ctx context.Context, videoID int, req model.MarkVideoPreviewRequest) (*model.MarkVideoPreviewResponse, error)

	// MarkVideoAsApproved marks a video as approved
	MarkVideoAsApproved(ctx context.Context, videoID int, req model.MarkVideoApprovedRequest) (*model.MarkVideoApprovedResponse, error)

	// GetVideo fetches a single video detail from the crawler API
	GetVideo(ctx context.Context, videoID int) (*model.CrawledVideo, error)

	// CountVideos counts all videos with the same filter logic as GetVideos but returns only the count
	CountVideos(ctx context.Context, params model.CrawlerVideoParams) (int, error)
}

var localCrawlerService ICrawlerService

// InitCrawlerService initializes the crawler service
func InitCrawlerService(service ICrawlerService) {
	localCrawlerService = service
}

// CrawlerService returns the initialized crawler service
func CrawlerService() ICrawlerService {
	if localCrawlerService == nil {
		panic("ICrawlerService not initialized")
	}
	return localCrawlerService
}
