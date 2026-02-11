package model

import (
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ReelApprovingStatus string

const (
	ReelApprovingStatusPending   ReelApprovingStatus = "pending"
	ReelApprovingStatusApproved  ReelApprovingStatus = "approved"
	ReelApprovingStatusRejected  ReelApprovingStatus = "rejected"
	ReelApprovingStatusDraft     ReelApprovingStatus = "draft"
	ReelApprovingStatusScheduled ReelApprovingStatus = "scheduled"
	ReelApprovingStatusPublished ReelApprovingStatus = "published"
)

type ApprovingStatusType struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type ReelStatus string

const (
	Published ReelStatus = "published"
	Draft     ReelStatus = "draft"
	Private   ReelStatus = "private"
	Deleted   ReelStatus = "deleted"
	Archived  ReelStatus = "archived"
	Liked     ReelStatus = "liked"
	Disliked  ReelStatus = "disliked"
	Shared    ReelStatus = "shared"
	Approved  ReelStatus = "approved"
	Rejected  ReelStatus = "rejected"
	Pending   ReelStatus = "pending"
)

type ReelScheduleStatus string

const (
	ReelScheduleStatusPending       ReelScheduleStatus = "pending"
	ReelScheduleStatusPublished     ReelScheduleStatus = "published"
	ReelScheduleStatusFailed        ReelScheduleStatus = "failed"
	ReelScheduleStatusPendingImport ReelScheduleStatus = "pending_import"
	ReelScheduleStatusImported      ReelScheduleStatus = "imported"
)

type ReelSchedule struct {
	ID          bson.ObjectID       `bson:"_id,omitempty" json:"id"`
	ReelID      string              `bson:"reel_id" json:"reel_id"`
	Type        PostTypes           `bson:"type" json:"type"`
	ScheduledAt time.Time           `bson:"scheduled_at" json:"scheduled_at"`
	Status      ReelScheduleStatus  `bson:"status" json:"status"`
	CreatedAt   time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time           `bson:"updated_at" json:"updated_at"`
	CreatedBy   string              `bson:"created_by" json:"created_by"`
	Metadata    *ReelImportSchedule `bson:"metadata" json:"metadata,omitempty"`
}

type ReelImportSchedule struct {
	Title          string     `bson:"title" json:"title"`
	Description    string     `bson:"description" json:"description,omitempty"`
	Media          string     `bson:"media" json:"media"`
	Content        string     `bson:"content" json:"content,omitempty"`
	Thumbnail      string     `bson:"thumbnail" json:"thumbnail,omitempty"`
	Tags           []string   `bson:"tags" json:"tags,omitempty"`
	ScheduledAt    time.Time  `bson:"scheduled_at" json:"scheduled_at"`
	IsAllowComment bool       `bson:"is_allow_comment" json:"is_allow_comment,omitempty"`
	Status         ReelStatus `bson:"status" json:"status,omitempty"`
	ShortUUID      string     `bson:"short_uuid" json:"short_uuid,omitempty"`
	VideoUUID      string     `bson:"video_uuid" json:"video_uuid,omitempty"`
}

type CreateReelScheduleArgs struct {
	ReelID      string    `json:"reel_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
}

type CreateReelScheduleItem struct {
	ReelID      string    `json:"reel_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
}

type CreateReelImportItem struct {
	Title          string     `json:"title" binding:"required"`
	Content        string     `json:"content" binding:"omitempty"`
	Description    string     `json:"description,omitempty"`
	MediaURL       string     `json:"media" binding:"required,url"`
	ThumbnailURL   string     `json:"thumbnail,omitempty"`
	Status         ReelStatus `json:"status,omitempty"`
	SoundURL       string     `json:"sound,omitempty"`
	Tags           []string   `json:"tags,omitempty"`
	ScheduledAt    time.Time  `json:"scheduled_at" binding:"required"`
	IsAllowComment bool       `json:"is_allow_comment"`
}

type CreateReelImportsBatchArgs struct {
	Imports []CreateReelImportItem `json:"imports" binding:"required,min=1,max=50"`
}

type CreateReelImportsBatchResponse struct {
	Successful   []ReelSchedule     `json:"successful"`
	Failed       []BatchImportError `json:"failed"`
	Total        int                `json:"total"`
	SuccessCount int                `json:"success_count"`
	FailureCount int                `json:"failure_count"`
}

type ReelImportResult struct {
	ScheduleID  string    `json:"schedule_id"`
	ReelID      string    `json:"reel_id,omitempty"`
	ImportID    int       `json:"import_id,omitempty"`
	VideoUUID   string    `json:"video_uuid,omitempty"`
	Status      string    `json:"status"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

type BatchImportError struct {
	Title       string `json:"title"`
	ScheduledAt string `json:"scheduled_at"`
	Error       string `json:"error"`
}

type PeerTubeImportRequest struct {
	TargetURL       string   `bson:"targetUrl" json:"targetUrl" binding:"required,url"`
	ChannelID       int      `bson:"channelId" json:"channelId" binding:"required"`
	Name            string   `bson:"name" json:"name" binding:"required"`
	Tags            []string `bson:"tags" json:"tags" binding:"required"`
	Privacy         int      `bson:"privacy" json:"privacy" binding:"required"`
	NSFW            bool     `bson:"nsfw" json:"nsfw"`
	WaitTranscoding bool     `bson:"waitTranscoding" json:"waitTranscoding"`
}

type PeerTubeImportResponse struct {
	ID        int                 `json:"id"`
	TargetURL string              `json:"targetUrl"`
	State     PeerTubeImportState `json:"state"`
	Error     interface{}         `json:"error"`
	UpdatedAt time.Time           `json:"updatedAt"`
	CreatedAt time.Time           `json:"createdAt"`
	Video     PeerTubeImportVideo `json:"video"`
}

type PeerTubeImportState struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type PeerTubeImportVideo struct {
	ID          int                `json:"id"`
	UUID        string             `json:"uuid"`
	ShortUUID   string             `json:"shortUUID"`
	URL         string             `json:"url"`
	Name        string             `json:"name"`
	Privacy     PeerTubePrivacy    `json:"privacy"`
	NSFW        bool               `json:"nsfw"`
	Description string             `json:"description"`
	IsLocal     bool               `json:"isLocal"`
	Duration    int                `json:"duration"`
	Views       int                `json:"views"`
	State       PeerTubeVideoState `json:"state"`
	Channel     PeerTubeChannel    `json:"channel"`
	Tags        []string           `json:"tags"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
}

type PeerTubeVideoState struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type PeerTubeChannel struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	URL         string `json:"url"`
	Host        string `json:"host"`
}

type CreateReelSchedulesBatchArgs struct {
	Schedules []CreateReelScheduleItem `json:"schedules" binding:"required,min=1,max=50"`
}

type CreateReelSchedulesBatchResponse struct {
	Successful   []ReelSchedule       `json:"successful"`
	Failed       []BatchScheduleError `json:"failed"`
	Total        int                  `json:"total"`
	SuccessCount int                  `json:"success_count"`
	FailureCount int                  `json:"failure_count"`
}

type BatchScheduleError struct {
	ReelID      string `json:"reel_id"`
	ScheduledAt string `json:"scheduled_at"`
	Error       string `json:"error"`
}

type UpdateReelScheduleArgs struct {
	ScheduledAt *time.Time          `json:"scheduled_at,omitempty"`
	Status      *ReelScheduleStatus `json:"status,omitempty"`
}

type ReelSchedulePaginationParams struct {
	Page     *int                `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize *int                `form:"pageSize" json:"pageSize" binding:"omitempty" default:"10"`
	Status   *ReelScheduleStatus `form:"status" json:"status,omitempty"`
	ReelID   *string             `form:"reel_id" json:"reel_id,omitempty"`
}

type ReelSchedulePaginationResponse struct {
	Schedules []ReelSchedule `json:"schedules"`
	Total     int64          `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"page_size"`
	TotalPage int            `json:"total_page"`
}

type ReelTypes string

const (
	ReelAlertType   ReelTypes = "alert"
	ReelWarningType ReelTypes = "warning"
	ReelDangerType  ReelTypes = "danger"
)

type ReelSort string

const (
	ReelSortedASC  ReelSort = "asc"
	ReelSortedDESC ReelSort = "desc"
)

type ApprovedReelStatusArgs struct {
	ReelID          string              `json:"reel_id" binding:"required"`
	Reason          *string             `json:"reason" binding:"omitempty"`
	Categories      []string            `json:"categories" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" binding:"omitempty"`
	UpdateReels     *UpdateReelDTO      `json:"update_reels" binding:"omitempty"`
}

type ApproveReelArgs struct {
	ReelID      string         `json:"reel_id" binding:"required"`
	Reason      *string        `json:"reason" binding:"omitempty"`
	UpdateReels *UpdateReelDTO `json:"update_reels" binding:"omitempty"`
}

type RejectReelArgs struct {
	ReelID string  `json:"reel_id" binding:"required"`
	Reason *string `json:"reason" binding:"omitempty"`
}

type ApproveReelCategoriesArgs struct {
	ReelID      string         `json:"reel_id" binding:"required"`
	Categories  []string       `json:"categories" binding:"omitempty"`
	UpdateReels *UpdateReelDTO `json:"update_reels" binding:"omitempty"`
}

type ApproveReelsArgs struct {
	ReelIDs []ApproveReelCategoriesArgs `json:"reel_ids" binding:"required,min=1"`
	Reason  *string                     `json:"reason" binding:"omitempty"`
}

type RejectReelsArgs struct {
	ReelIDs []string `json:"reel_ids" binding:"required,min=1"`
	Reason  *string  `json:"reason" binding:"omitempty"`
}

type UpdateReelsStatusArgs struct {
	ReelIDs []string `json:"reel_ids" binding:"required,min=1"`
}

type StatsVideos struct {
	TotalLikes    int64 `json:"total_likes" bson:"total_likes"`
	TotalViews    int64 `json:"total_views" bson:"total_views"`
	TotalVideos   int64 `json:"total_videos" bson:"total_videos"`
	TotalShares   int64 `json:"total_shares" bson:"total_shares"`
	TotalComments int64 `json:"total_comments" bson:"total_comments"`
}

// Enhanced dashboard stats models
type ReelDashboardStats struct {
	Overview          StatsOverview         `json:"overview"`
	EngagementMetrics EngagementMetrics     `json:"engagement_metrics"`
	ContentMetrics    ContentMetrics        `json:"content_metrics"`
	GrowthMetrics     GrowthMetrics         `json:"growth_metrics"`
	TrendingMetrics   TrendingMetrics       `json:"trending_metrics"`
	UserActivity      UserActivityStats     `json:"user_activity"`
	TimeSeriesData    []TimeSeriesDataPoint `json:"time_series_data"`
	TopPerformers     TopPerformersStats    `json:"top_performers"`
}

type StatsOverview struct {
	TotalReels       int64     `json:"total_reels"`
	TotalViews       int64     `json:"total_views"`
	TotalLikes       int64     `json:"total_likes"`
	TotalComments    int64     `json:"total_comments"`
	TotalShares      int64     `json:"total_shares"`
	ActiveUsers      int64     `json:"active_users"`
	AverageWatchTime float64   `json:"average_watch_time"`
	EngagementRate   float64   `json:"engagement_rate"`
	LastUpdated      time.Time `json:"last_updated"`
}

type EngagementMetrics struct {
	AverageLikesPerReel    float64 `json:"average_likes_per_reel"`
	AverageCommentsPerReel float64 `json:"average_comments_per_reel"`
	AverageViewsPerReel    float64 `json:"average_views_per_reel"`
	LikeToViewRatio        float64 `json:"like_to_view_ratio"`
	CommentToViewRatio     float64 `json:"comment_to_view_ratio"`
	ShareToViewRatio       float64 `json:"share_to_view_ratio"`
	BounceRate             float64 `json:"bounce_rate"`
	RetentionRate          float64 `json:"retention_rate"`
}

type ContentMetrics struct {
	TotalVideos    int64 `json:"total_videos"`
	TotalArticles  int64 `json:"total_articles"`
	TotalScheduled int64 `json:"total_scheduled"`
	TotalDraft     int64 `json:"total_draft"`
	TotalPublished int64 `json:"total_published"`
	TotalRejected  int64 `json:"total_rejected"`
	TotalPending   int64 `json:"total_pending"`
	TotalApproved  int64 `json:"total_approved"`
	// Video Report Statistics
	TotalReportsPending  int64      `json:"total_reports_pending"`
	TotalReportsResolved int64      `json:"total_reports_resolved"`
	TotalReportsRejected int64      `json:"total_reports_rejected"`
	AverageVideoDuration float64    `json:"average_video_duration"`
	MostUsedTags         []TagStats `json:"most_used_tags"`
}

type GrowthMetrics struct {
	NewReelsToday      int64             `json:"new_reels_today"`
	NewReelsThisWeek   int64             `json:"new_reels_this_week"`
	NewReelsThisMonth  int64             `json:"new_reels_this_month"`
	ViewsGrowthRate    float64           `json:"views_growth_rate"`
	LikesGrowthRate    float64           `json:"likes_growth_rate"`
	CommentsGrowthRate float64           `json:"comments_growth_rate"`
	UsersGrowthRate    float64           `json:"users_growth_rate"`
	WeeklyGrowth       []GrowthDataPoint `json:"weekly_growth"`
	MonthlyGrowth      []GrowthDataPoint `json:"monthly_growth"`
}

type TrendingMetrics struct {
	TrendingReels []TrendingReel `json:"trending_reels"`
	ViralReels    []TrendingReel `json:"viral_reels"`
	HotTopics     []string       `json:"hot_topics"`
	TrendingTags  []TagStats     `json:"trending_tags"`
}

type UserActivityStats struct {
	DailyActiveUsers   int64       `json:"daily_active_users"`
	WeeklyActiveUsers  int64       `json:"weekly_active_users"`
	MonthlyActiveUsers int64       `json:"monthly_active_users"`
	NewUsersToday      int64       `json:"new_users_today"`
	NewUsersThisWeek   int64       `json:"new_users_this_week"`
	NewUsersThisMonth  int64       `json:"new_users_this_month"`
	TopContributors    []UserStats `json:"top_contributors"`
}

type TimeSeriesDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Comments  int64     `json:"comments"`
	Shares    int64     `json:"shares"`
	Reels     int64     `json:"reels"`
}

type TopPerformersStats struct {
	TopViewedReels    []ReelPerformance `json:"top_viewed_reels"`
	TopLikedReels     []ReelPerformance `json:"top_liked_reels"`
	TopCommentedReels []ReelPerformance `json:"top_commented_reels"`
	TopSharedReels    []ReelPerformance `json:"top_shared_reels"`
}

type TrendingReel struct {
	ReelID     string    `json:"reel_id"`
	Title      string    `json:"title"`
	Score      float64   `json:"trending_score"`
	Views      int64     `json:"views"`
	Likes      int64     `json:"likes"`
	Comments   int64     `json:"comments"`
	GrowthRate float64   `json:"growth_rate"`
	CreatedAt  time.Time `json:"created_at"`
}

type TagStats struct {
	Tag        string  `json:"tag"`
	Count      int64   `json:"count"`
	GrowthRate float64 `json:"growth_rate"`
}

type GrowthDataPoint struct {
	Period string  `json:"period"`
	Reels  int64   `json:"reels"`
	Views  int64   `json:"views"`
	Likes  int64   `json:"likes"`
	Growth float64 `json:"growth_rate"`
}

type UserStats struct {
	UserID     string  `json:"user_id"`
	Username   string  `json:"username"`
	ReelsCount int64   `json:"reels_count"`
	TotalViews int64   `json:"total_views"`
	TotalLikes int64   `json:"total_likes"`
	Engagement float64 `json:"engagement_score"`
}

type ReelPerformance struct {
	ReelID    string    `json:"reel_id"`
	Title     string    `json:"title"`
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Comments  int64     `json:"comments"`
	Shares    int64     `json:"shares"`
	Score     float64   `json:"performance_score"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Stats request/response models
type DashboardStatsRequest struct {
	Period    string     `json:"period" binding:"omitempty,oneof=day week month quarter year"` // day, week, month, quarter, year
	StartDate *time.Time `json:"start_date" binding:"omitempty"`
	EndDate   *time.Time `json:"end_date" binding:"omitempty"`
	Metrics   []string   `json:"metrics" binding:"omitempty"` // specific metrics to include
	Limit     int        `json:"limit" binding:"omitempty,min=1,max=100"`
}

type DashboardStatsResponse struct {
	Stats    ReelDashboardStats `json:"stats"`
	Metadata StatsMetadata      `json:"metadata"`
}

type StatsMetadata struct {
	GeneratedAt  time.Time `json:"generated_at"`
	DataPeriod   string    `json:"data_period"`
	TotalRecords int64     `json:"total_records"`
	CacheExpiry  time.Time `json:"cache_expiry"`
}

// Logs models for repository methods
type ReelEngagementData struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Comments  int64     `json:"comments"`
	Shares    int64     `json:"shares"`
	CreatedAt time.Time `json:"created_at"`
	OwnerID   string    `json:"owner_id"`
}

type TagData struct {
	Tag        string  `json:"tag"`
	Count      int64   `json:"count"`
	GrowthRate float64 `json:"growth_rate"`
}

type ContributorData struct {
	UserID        string  `json:"user_id"`
	Username      string  `json:"username"`
	ReelsCount    int64   `json:"reels_count"`
	TotalViews    int64   `json:"total_views"`
	TotalLikes    int64   `json:"total_likes"`
	TotalComments int64   `json:"total_comments"`
	Engagement    float64 `json:"engagement_score"`
}

type ReelMetricData struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Comments  int64     `json:"comments"`
	Shares    int64     `json:"shares"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}

type ApprovedReelsBaseInfo struct {
	Reason          *string             `json:"reason" bson:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" bson:"approving_status" binding:"required"`
	ApprovedBy      string              `json:"approved_by" bson:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" bson:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" bson:"updated_at" binding:"required"`
	ReelID          string              `json:"reel_id" bson:"reel_id" binding:"required"`
	ID              bson.ObjectID       `bson:"_id,omitempty" json:"id" binding:"omitempty"`
}

type ApprovedReelBaseResponse struct {
	ID              bson.ObjectID       `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Reason          *string             `json:"reason" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `json:"approving_status" binding:"required"`
	ApprovedBy      uuid.UUID           `json:"approved_by" binding:"required"`
	CreatedAt       time.Time           `json:"created_at" binding:"required"`
	UpdatedAt       time.Time           `json:"updated_at" binding:"required"`
}

type UpdateReelArgs struct {
	Content        *string    `json:"content,omitempty"`
	Media          []string   `json:"media,omitempty"`
	Thumbnail      FileUpload `json:"thumbnail,omitempty"`
	Title          *string    `json:"title" bson:"title"`
	Info           *string    `json:"info" bson:"info"`
	Sound          string     `json:"sound,omitempty"`
	Status         ReelStatus `json:"status,omitempty"`
	Value          *string    `json:"value" bson:"value"`
	Tags           []string   `json:"tags" bson:"tags" binding:"omitempty,min=1,max=5,min=2,max=30"`
	Description    *string    `json:"description" bson:"description"`
	IsAllowComment *bool      `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type UpdateReelDTO struct {
	Content        *string  `json:"content,omitempty"`
	Media          []string `json:"media,omitempty"`
	Thumbnail      string   `json:"thumbnail,omitempty"`
	Title          *string  `json:"title" bson:"title"`
	Tags           []string `json:"tags" bson:"tags" binding:"omitempty,min=1"`
	Description    *string  `json:"description" bson:"description"`
	IsAllowComment *bool    `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	Categories     []string `json:"categories" bson:"categories" binding:"omitempty,min=1"`
	Platforms      []string `json:"platforms" bson:"platforms" binding:"omitempty,min=1"`
}

type FileUpload struct {
	StrBase64 string  `json:"str_base64" bson:"str_base64"`
	ByteFile  []byte  `json:"byte_file" bson:"byte_file"`
	Filename  *string `json:"filename" bson:"filename" binding:"omitempty"`
}

type CreateReelForDashboardArgs struct {
	Content        string     `json:"content" binding:"omitempty"`
	Media          []string   `json:"media" binding:"required"`
	Thumbnail      *string    `json:"thumbnail" binding:"omitempty,url"`
	Playlist       *[]string  `json:"playlist" binding:"omitempty"`
	Types          *PostTypes `json:"type" binding:"omitempty"`
	Sound          string     `json:"sound" binding:"omitempty"`
	Title          string     `json:"title" binding:"required"`
	Description    string     `json:"description" binding:"omitempty"`
	Tags           []string   `json:"tags" binding:"omitempty"`
	ScheduledAt    *time.Time `json:"scheduled_at" binding:"omitempty"`
	IsAllowComment bool       `json:"is_allow_comment" binding:"omitempty" default:"true"`
	Categories     []string   `form:"categories" json:"categories" binding:"omitempty"`
	CrawlerID      *string    `json:"crawler_id" binding:"omitempty"`
}

type CreateArticleForUserArgs struct {
	CreateReelForDashboardArgs
	Status     ReelStatus `bson:"status" json:"status" binding:"oneof=published draft private archived"`
	Categories []string   `form:"categories" json:"categories" binding:"omitempty"`
	Platforms  []string   `form:"platforms" json:"platforms" binding:"omitempty"`
}

type CreateReelArgs struct {
	Content        string               `json:"content" binding:"omitempty"`
	Media          []FileUpload         `json:"media,omitempty"`
	Thumbnail      FileUpload           `json:"thumbnail,omitempty"`
	Sound          string               `json:"sound,omitempty"`
	Title          string               `json:"title" bson:"title" binding:"required"`
	Description    string               `json:"description" bson:"description"`
	Tags           []string             `json:"tags" bson:"tags" binding:"omitempty,min=1,max=4"`
	Status         ReelStatus           `bson:"status" json:"status" binding:"oneof=published draft private archived"`
	ApprovedStatus *ReelApprovingStatus `json:"approved_status" bson:"approved_status" binding:"omitempty"`
	ScheduledAt    *time.Time           `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	IsAllowComment bool                 `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type ReelResponse struct {
	ReelBaseInfo
	Owner               *AuthorBaseInfoDto `bson:"owner" json:"owner"`
	Likes               int                `bson:"likes" json:"likes"`
	Dislikes            int                `bson:"dislikes" json:"dislikes"`
	Views               int                `bson:"views" json:"views"`
	TotalUnreadComments int64              `bson:"total_unread_comments" json:"total_unread_comments" binding:"omitempty"`
	TotalComments       int                `json:"total_comments"`
	OldestUnreadComment *int64             `json:"oldest_unread_comment" bson:"oldest_unread_comment" binding:"omitempty"`
	Liked               bool               `json:"liked"`
	IsTrending          bool               `bson:"is_trending" json:"is_trending" binding:"omitempty"`
}

type ReelPaginationParams struct {
	Page            *int                `form:"page" json:"page" binding:"omitempty" default:"1"`
	PageSize        *int                `form:"page_size" json:"page_size" binding:"omitempty" default:"10"`
	Tags            []string            `form:"tags" json:"tags" binding:"omitempty"`
	Playlist        []string            `form:"playlist" json:"playlist" binding:"omitempty"`
	IgnoreID        []string            `form:"ignore_id" json:"ignore_id" binding:"omitempty"`
	Categories      []string            `form:"categories" json:"categories" binding:"omitempty"`
	Platforms       []string            `form:"platforms" json:"platforms" binding:"omitempty"`
	Keywords        []string            `form:"keywords" json:"keywords" binding:"omitempty"`
	ApprovingStatus ReelApprovingStatus `form:"approving_status" json:"approving_status,omitempty"`
	Status          ReelStatus          `form:"status" json:"status,omitempty"`
	Sort            *string             `form:"sort" json:"sort,omitempty"`
	Search          *string             `form:"search" json:"search,omitempty"`
	Platform        *string             `form:"platform" json:"platform,omitempty"`
	Sorted          *ReelSort           `form:"sorted" json:"sorted,omitempty"`
}

type ReelPaginationResponse struct {
	Reels     []ReelResponse `json:"reels"`
	Total     int            `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"page_size"`
	TotalPage int            `json:"total_page"`
}

type ReelCursorParams struct {
	Cursor          *string             `form:"cursor" json:"cursor,omitempty"`
	ApprovingStatus ReelApprovingStatus `form:"approving_status" json:"approving_status,omitempty"`
	Status          ReelStatus          `form:"status" json:"status,omitempty"`
	Limit           *int                `form:"limit" json:"limit,omitempty"`
	IsOwner         *bool               `form:"is_owner" json:"is_owner,omitempty"`
	Sort            *string             `form:"sort" json:"sort,omitempty"`
	Search          *string             `form:"search" json:"search,omitempty"`
	Tags            []string            `form:"tags" json:"tags,omitempty"`
	Playlist        []string            `form:"playlist" json:"playlist,omitempty"`
	Platforms       []string            `form:"platforms" json:"platforms,omitempty"`
	Sorted          *ReelSort           `form:"sorted" json:"sorted,omitempty"`
}

type ReelCursorResponse struct {
	Reels         []ReelResponse `json:"reels"`
	Total         int            `json:"total"`
	NumberOfItems int            `json:"number_of_items"`
	HasNext       bool           `json:"has_next"`
	NextCursor    string         `json:"next_cursor"`
}

type ReelBaseInfo struct {
	ID                 string                 `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Title              string                 `json:"title" bson:"title"`
	Type               PostTypes              `json:"type" bson:"type"`
	Description        string                 `json:"description" bson:"description"`
	OwnerID            string                 `bson:"owner_id" json:"owner_id"`
	Content            string                 `bson:"content" json:"content" binding:"omitempty"`
	Language           string                 `bson:"language" json:"language" binding:"omitempty"`
	Categories         []string               `bson:"categories" json:"categories" binding:"omitempty"`
	Platforms          []string               `bson:"platforms" json:"platforms" binding:"omitempty"`
	Media              []Media                `bson:"media,omitempty" json:"media,omitempty"`
	Thumbnail          Media                  `bson:"thumbnail,omitempty" json:"thumbnail,omitempty"`
	Sound              Media                  `bson:"sound,omitempty" json:"sound,omitempty"`
	Tags               []string               `json:"tags" bson:"tags"`
	Playlist           *[]string              `json:"playlist" bson:"playlist" binding:"omitempty"`
	Status             ReelStatus             `bson:"status" json:"status"`
	ApprovingStatus    ReelApprovingStatus    `bson:"approving_status" json:"approving_status"`
	Reason             *string                `bson:"reason" json:"reason" binding:"omitempty"`
	Participants       []string               `json:"participants" bson:"participants"`
	IsAllowComment     bool                   `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	IsHidden           bool                   `json:"is_hidden" bson:"is_hidden"`
	CreatedAt          time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time              `bson:"updated_at" json:"updated_at"`
	UpdatedBy          *string                `bson:"updated_by" json:"updated_by"`
	ScheduledAt        *time.Time             `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	NotificationStatus NotificationSentStatus `json:"notification_status" bson:"notification_status"`
	PeerTubeVideoUUID  *string                `bson:"peer_tube_video_uuid,omitempty" json:"peer_tube_video_uuid,omitempty"`
	CrawlerID          *string                `bson:"crawler_id,omitempty" json:"crawler_id,omitempty"`
	IsInternalOwner    *bool                  `bson:"is_internal_owner,omitempty" json:"is_internal_owner,omitempty"`
	Metadata           *PeerTubeImportRequest `bson:"metadata," json:"metadata,omitempty"`
}

type ReelBaseStats struct {
	ReelID        string `bson:"_id,omitempty" json:"reel_id"`
	Likes         int    `bson:"likes" json:"likes"`
	Dislikes      int    `bson:"dislikes" json:"dislikes"`
	Views         int    `bson:"views" json:"views"`
	TotalComments int    `bson:"total_comments" json:"total_comments"`
	IsTrending    bool   `bson:"is_trending" json:"is_trending" binding:"omitempty"`
}

type CreateReelComment struct {
	ReplyToCommentID *int   `json:"reply_to_comment_id" binding:"omitempty"`
	Content          string `json:"content" binding:"required"`
}

// CreateReelCommentRequest represents the request to create a new comment or reply
type CreateReelCommentRequest struct {
	ReelID           string `json:"reel_id" binding:"omitempty"`
	ReplyToCommentID *int   `json:"reply_to_comment_id" binding:"omitempty"`
	Content          string `json:"content" binding:"required"`
}

type ReelSimpleComment struct {
	ID               int                `json:"id" `
	ReelID           string             `json:"reel_id"`
	CommenterID      string             `json:"commenter_id" `
	Commenter        AuthorBaseInfoDto  `json:"commenter"`
	Content          string             `json:"content"`
	Replies          int64              `json:"replies"`
	IsOwner          *bool              `json:"is_owner"`
	IsRead           bool               `json:"is_read"`
	ParentCommentID  *int               `json:"parent_comment_id,omitempty" binding:"omitempty"`
	ReplyToCommentID *int               `json:"reply_to_comment_id,omitempty" binding:"omitempty"`
	ReplyToComment   *ReelSimpleComment `json:"reply_to_comment" binding:"omitempty"`
	CreatedAt        time.Time          `json:"created_at" `
	UpdatedAt        time.Time          `json:"updated_at" `
}

type ReelComment struct {
	ReelSimpleComment
	Replies []ReelSimpleComment `json:"replied_comments"`
}

type ReelCommentRepliesResponse struct {
	Replies      []ReelSimpleComment `json:"replied_comments"`
	TotalComment int                 `json:"total_comment"`
	TotalCount   int                 `json:"total_count"`
	HasNext      bool                `json:"has_next"`
	NextCursor   string              `json:"next_cursor"`
}

type ReelCommentResponse struct {
	Comments     []ReelComment `json:"comments"`
	TotalComment int           `json:"total_comment"`
	TotalCount   int           `json:"total_count"`
	HasNext      bool          `json:"has_next"`
	NextCursor   string        `json:"next_cursor"`
}

type MarkReelCommentNotificationsReadRequest struct {
	NotificationIDs []int `json:"notification_ids" binding:"required,min=1,dive,required"`
}

type MarkAllReelNotificationsReadRequest struct {
	ReelID string `json:"reel_id" binding:"required"`
}

type NotifyVideoViewRequest struct {
	CurrentTime int    `json:"current_time"`
	ViewEvent   string `json:"view_event"`
}

type CachedVideoSession struct {
	CurrentTime int64  `json:"currentTime"`
	SessionID   string `json:"sessionId"`
}

type ReelMappedInfo struct {
	CreatorID    string   `json:"creator_id"`
	UploadTime   int64    `json:"upload_time"`
	DurationMs   *int     `json:"duration_ms"`
	Category     []string `json:"category"`
	Tags         []string `json:"tags"`
	Language     string   `json:"language"`
	SoundID      string   `json:"sound_id"`
	ThumbnailURL string   `json:"thumbnail_url"`
	IsTrending   bool     `json:"is_trending"`
}
