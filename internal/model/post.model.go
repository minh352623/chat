package model

import (
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PostStatus string
type PostTypes string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
	PostStatusPrivate   PostStatus = "private"
	PostStatusDeleted   PostStatus = "deleted"
	PostStatusArchived  PostStatus = "archived"
)

const (
	PostAlertType   PostTypes = "alert"
	PostWarningType PostTypes = "warning"
	PostDangerType  PostTypes = "danger"
	PostReelType    PostTypes = "reel"
	PostArticleType PostTypes = "article"
)

type Post struct {
	ID                 bson.ObjectID          `bson:"_id,omitempty" json:"id" binding:"omitempty"`
	Title              string                 `json:"title" bson:"title"`
	Type               PostTypes              `json:"type" bson:"type"`
	Info               string                 `json:"info" bson:"info"`
	Value              string                 `json:"value" bson:"value"`
	Description        string                 `json:"description" bson:"description" binding:"required"`
	OwnerID            string                 `bson:"owner_id" json:"owner_id"`
	Content            string                 `bson:"content" json:"content"`
	Media              []Media                `bson:"media,omitempty" json:"media,omitempty"`
	Sound              string                 `json:"sound,omitempty"`
	Likes              int                    `bson:"likes" json:"likes"`
	Tags               []string               `json:"tags" bson:"tags"`
	Status             PostStatus             `bson:"status" json:"status"`
	TotalComments      int                    `bson:"total_comments" json:"total_comments"`
	Participants       []string               `json:"participants" bson:"participants" binding:"required"`
	IsAllowComment     bool                   `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	CreatedAt          time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time              `bson:"updated_at" json:"updated_at"`
	ScheduledAt        *time.Time             `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	NotificationID     *string                `json:"notification_id" bson:"notification_id" binding:"omitempty"`
	UpdatedBy          *string                `json:"updated_by" bson:"updated_by" binding:"omitempty"`
	IsRead             *bool                  `json:"is_read" bson:"is_read" binding:"omitempty"`
	NotificationStatus NotificationSentStatus `json:"notification_status" bson:"notification_status" default:"sent"`
	PeerTubeVideoUUID  *string                `json:"peer_tube_video_uuid,omitempty" bson:"peer_tube_video_uuid,omitempty"`
}

type PostInfo struct {
	Post
	Liked  bool              `json:"liked"`
	IsRead bool              `json:"is_read"`
	Author AuthorBaseInfoDto `json:"author"`
}

type PostsCursorResponse struct {
	Posts      []PostInfo `json:"posts"`
	TotalCount int64      `json:"total_count"`
	HasNext    bool       `json:"has_next"`
	NextCursor string     `json:"next_cursor,omitempty"`
}

type UserReactToPost struct {
	AuthorBaseInfoDto
	ReactedAtTime time.Time `json:"reacted_at_time"`
}

type UserReactToPostCursorResponse struct {
	Users      []UserReactToPost `json:"users"`
	TotalCount int64             `json:"total_count"`
	HasNext    bool              `json:"has_next"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

type PostWithComments struct {
	Post
	Comments []CommentReply `json:"comments"`
}

type Media struct {
	Type        string `bson:"type" json:"type"` // image, video, etc.
	URL         string `bson:"url" json:"url"`
	Duration    *int   `bson:"duration" json:"duration"`
	Poster      string `bson:"poster" json:"poster"`
	DownloadURL string `bson:"download_url" json:"download_url"`
}

type PostLike struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PostID    bson.ObjectID `bson:"post_id" json:"post_id"`
	UserID    string        `bson:"user_id" json:"user_id"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

type ConditionDto struct {
	Attribute string   `json:"attribute" binding:"required"`
	Condition string   `json:"condition" binding:"required"`
	Value     []string `json:"value" binding:"required"`
}

type CreatePostRequest struct {
	Content        string       `json:"content" binding:"required"`
	Media          []string     `json:"media,omitempty"`
	Sound          string       `json:"sound,omitempty"`
	Title          string       `json:"title" bson:"title"`
	Type           PostTypes    `json:"type" bson:"type"`
	Info           string       `json:"info" bson:"info"`
	Value          string       `json:"value" bson:"value"`
	Description    string       `json:"description" bson:"description"`
	Tags           []string     `json:"tags" bson:"tags"`
	Status         PostStatus   `bson:"status" json:"status"`
	Participants   []string     `json:"participants" bson:"participants"`
	Conditions     ConditionDto `json:"conditions" bson:"conditions"`
	ScheduledAt    *time.Time   `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	IsAllowComment bool         `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
}

type NotificationRecipientDto struct {
	DepartmentSlugs []string    `json:"departmentSlugs"`
	MajorSlugs      []string    `json:"majorSlugs"`
	ClassSlugs      []string    `json:"classSlugs"`
	StudentIds      []uuid.UUID `json:"studentIds"`
	CohortSlugs     []string    `json:"cohortSlugs"`
}

type DashboardNotificationDto struct {
	Title       string                   `json:"title" binding:"required"`
	Icon        *string                  `json:"icon"`
	Bell        *string                  `json:"bell"`
	Type        string                   `json:"type" binding:"required,oneof=notice warning"`
	ScheduledAt *time.Time               `json:"scheduledAt"`
	Recipient   NotificationRecipientDto `json:"recipient" binding:"required"`
	Message     string                   `json:"message" binding:"required"`
}

type UpdatePostRequest struct {
	Content     string     `json:"content,omitempty"`
	Media       []Media    `json:"media,omitempty"`
	Status      PostStatus `json:"status,omitempty"`
	ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
}

type PostResponse struct {
	ID                  string                 `json:"id"`
	Title               string                 `json:"title" bson:"title"`
	Type                PostTypes              `json:"type" bson:"type"`
	Info                string                 `json:"info" bson:"info"`
	Value               string                 `json:"value" bson:"value"`
	Description         string                 `json:"description" bson:"description" binding:"required"`
	OwnerID             string                 `bson:"owner_id" json:"owner_id"`
	Content             string                 `bson:"content" json:"content"`
	Media               []Media                `bson:"media,omitempty" json:"media,omitempty"`
	Sound               string                 `json:"sound,omitempty"`
	Likes               int                    `bson:"likes" json:"likes"`
	TotalUnreadComments int64                  `bson:"total_unread_comments" json:"total_unread_comments" binding:"omitempty"`
	TotalComments       int                    `json:"total_comments"`
	OldestUnreadComment *string                `json:"oldest_unread_comment" bson:"oldest_unread_comment" binding:"omitempty"`
	Tags                []string               `json:"tags" bson:"tags"`
	Status              PostStatus             `bson:"status" json:"status"`
	Liked               bool                   `json:"liked"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
	Participants        []string               `json:"participants" bson:"participants" binding:"required"`
	IsAllowComment      bool                   `json:"is_allow_comment" bson:"is_allow_comment" binding:"omitempty" default:"true"`
	ScheduledAt         *time.Time             `json:"scheduled_at" bson:"scheduled_at" binding:"omitempty"`
	NotificationStatus  NotificationSentStatus `json:"notification_status" bson:"notification_status" default:"sent"`
	PeerTubeVideoUUID   *string                `bson:"peer_tube_video_uuid,omitempty" json:"peer_tube_video_uuid,omitempty"`
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	TotalCount int64          `json:"total_count"`
	HasNext    bool           `json:"has_next"`
	NextCursor string         `json:"next_cursor,omitempty"`
}
