package crawler

import (
	"ecom/internal/controller/crawler"

	"github.com/gin-gonic/gin"
)

type CrawlerRouter struct{}

func (cr *CrawlerRouter) InitCrawlerRouter(Router *gin.RouterGroup) {
	crawlerRouter := Router.Group("crawler")
	{
		// Public endpoints - no authentication required

		crawlerRouter.GET("/videos", crawler.Crawler.GetVideos)
		crawlerRouter.GET("/videos/:video_id", crawler.Crawler.GetVideo)
		crawlerRouter.PATCH("/videos/:video_id/preview", crawler.Crawler.MarkVideoAsReviewed)
		crawlerRouter.PUT("/videos/:video_id/approved", crawler.Crawler.MarkVideoAsApproved)
	}
}
