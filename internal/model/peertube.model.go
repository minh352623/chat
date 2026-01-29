package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type DetailSimpleVideoResponse struct {
	ID                 int                 `json:"id"`
	Likes              int                 `json:"likes,omitempty"`
	Dislikes           int                 `json:"dislikes,omitempty"`
	Views              int                 `json:"views,omitempty"`
	Comments           int                 `json:"comments,omitempty"`
	Duration           int                 `json:"duration,omitempty"`
	UUID               string              `json:"uuid"`
	ShortUUID          string              `json:"shortUUID"`
	Name               string              `json:"name"`
	Description        string              `json:"description,omitempty"`
	Support            string              `json:"support,omitempty"`
	ThumbnailPath      string              `json:"thumbnailPath"`
	PreviewPath        string              `json:"previewPath"`
	Tags               []string            `json:"tags,omitempty"`
	CreatedAt          time.Time           `json:"createdAt,omitempty"`
	UpdatedAt          time.Time           `json:"updatedAt,omitempty"`
	StreamingPlaylists []StreamingPlaylist `json:"streamingPlaylists"`
	Files              []PlaylistFile      `json:"files"`
	CommentsPolicy     CommentsPolicy      `json:"commentsPolicy,omitempty"`
	Account            Account             `json:"account,omitempty"`
	Privacy            PeerTubePrivacy     `json:"privacy,omitempty"`
	State              VideoState          `json:"state,omitempty"`
}

type VideoState struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type Resolution struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type StreamingPlaylist struct {
	ID          int            `json:"id"`
	Type        int            `json:"type"`
	PlaylistURL string         `json:"playlistUrl"`
	SegmentsSha string         `json:"segmentsSha256Url"`
	Files       []PlaylistFile `json:"files"`
}

type PlaylistFile struct {
	ID              int        `json:"id"`
	Resolution      Resolution `json:"resolution"`
	FileUrl         string     `json:"fileUrl"`
	PlaylistUrl     string     `json:"playlistUrl"`
	FileDownloadURL string     `json:"fileDownloadUrl"`
}

type PeerTubeOAuthClientResponse struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type PeerTubeTokenResponse struct {
	TokenType             string `json:"token_type"`
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	ExpiresIn             int    `json:"expires_in"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
}

type PeerTubeUserAccount struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password,omitempty"`
	DisplayName string `json:"displayName"`
	Role        int    `json:"role" binding:"omitempty"`
}

type AccountAvatar struct {
	FileURL string `json:"fileUrl"`
}

type Account struct {
	ID          int             `json:"id"`
	CreatedAt   time.Time       `json:"createdAt"`
	DisplayName string          `json:"displayName"`
	Description *string         `json:"description"`
	UpdatedAt   time.Time       `json:"updatedAt"`
	UserID      int             `json:"userId"`
	Avatar      []AccountAvatar `json:"avatar"`
}

type PeerTubeUserByUserIDResponse struct {
	Username      string  `json:"username"`
	Email         string  `json:"email"`
	EmailVerified *bool   `json:"emailVerified"`
	Account       Account `json:"account"`
	VideoChannels []struct {
		ID int `json:"id"`
	} `json:"videoChannels"`
}

type PeerTubeAccountByUsernameResponse struct {
	URL                   string    `json:"url"`
	Name                  string    `json:"name"`
	Host                  string    `json:"host"`
	Avatars               []string  `json:"avatars"`
	ID                    int       `json:"id"`
	HostRedundancyAllowed bool      `json:"hostRedundancyAllowed"`
	FollowingCount        int       `json:"followingCount"`
	FollowersCount        int       `json:"followersCount"`
	CreatedAt             time.Time `json:"createdAt"`
	DisplayName           string    `json:"displayName"`
	Description           *string   `json:"description"`
	UpdatedAt             time.Time `json:"updatedAt"`
	UserID                int       `json:"userId"`
}

type PeerTubeBaseVideoUploadRequest struct {
	Name            string               `json:"name"`
	FileName        string               `json:"filename"`
	FileSize        int64                `json:"-"`
	ThumbnailFile   FileUpload           `json:"thumbnailFile,omitempty"`
	Video           []byte               `json:"video"`
	Description     string               `json:"description,omitempty"`
	Support         string               `json:"support,omitempty"`
	Privacy         PeerTubeVideoPrivacy `json:"privacy"`
	Category        string               `json:"category,omitempty"`
	Tags            []string             `json:"tags,omitempty"`
	CommentsPolicy  int                  `json:"commentsPolicy,omitempty"`
	WaitTranscoding bool                 `json:"waitTranscoding,omitempty"`
	IsAllowComment  bool                 `json:"isAllowComment,omitempty"`
}

type PeerTubeVideoUploadRequest struct {
	ChannelID       int                  `json:"channelId"`
	Name            string               `json:"name"`
	FileName        string               `json:"filename"`
	FileSize        int64                `json:"-"`
	Description     string               `json:"description,omitempty"`
	Support         string               `json:"support,omitempty"`
	Privacy         PeerTubeVideoPrivacy `json:"privacy"`
	Category        string               `json:"category,omitempty"`
	Tags            []string             `json:"tags,omitempty"`
	CommentsPolicy  int                  `json:"commentsPolicy,omitempty"`
	WaitTranscoding bool                 `json:"waitTranscoding,omitempty"`
	ThumbnailFile   FileUpload           `json:"thumbnailfile,omitempty"`
}

type PeerTubeVideoUpdateRequest struct {
	Name           string               `json:"name,omitempty"`
	Description    string               `json:"description,omitempty"`
	Support        string               `json:"support,omitempty"`
	Privacy        PeerTubeVideoPrivacy `json:"privacy,omitempty"`
	Category       string               `json:"category,omitempty"`
	Tags           []string             `json:"tags,omitempty"`
	CommentsPolicy *int                 `json:"commentsPolicy,omitempty"`
	ThumbnailFile  FileUpload           `json:"thumbnailfile,omitempty"`
}

type CommentsPolicy struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type VideoDetailsResponse struct {
	DetailSimpleVideoResponse
	PlaylistURL string `json:"playlistUrl"`
}

type VideoUploadResponse struct {
	Video   *Video                `json:"video,omitempty"`
	Details *VideoDetailsResponse `json:"details,omitempty"`
}

type Video struct {
	ID        int    `json:"id,omitempty"`
	ShortUUID string `json:"shortUUID,omitempty"`
	UUID      string `json:"uuid,omitempty"`
}

type PeerTubeVideoResponse struct {
	ID          int       `json:"id"`
	UUID        string    `json:"uuid"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Privacy     string    `json:"privacy"`
	State       string    `json:"state"` // "published", "to transcode", "to import", "waiting for live stream", etc.
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Duration    int       `json:"duration"`
}

type PeerTubeUploadSession struct {
	VideoID   string
	UploadURL string
	FieldName string
}

type PeerTubeUserMapping struct {
	UserID             string    `bson:"user_id" json:"user_id"` // Your SSO user ID
	AccountID          int       `bson:"account_id" json:"account_id"`
	Role               string    `bson:"role" json:"role"`
	PeerTubeUsername   string    `bson:"peertube_username" json:"peertube_username"`
	PeerTubeUserID     int       `bson:"peertube_user_id" json:"peertube_user_id"`
	PeerTubeChannelIDs []int     `bson:"peertube_channel_ids" json:"peertube_channel_ids"`
	PeerTubePassword   string    `bson:"peertube_password" json:"peertube_password"`
	CreatedAt          time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time `bson:"updated_at" json:"updated_at"`
}

type PeerTubeVideoMapping struct {
	ReelID                 string    `bson:"reel_id" json:"reel_id"`
	PeerTubeVideoID        string    `bson:"peertube_video_id" json:"peertube_video_id"`
	PeerTubeVideoNumID     int       `bson:"peertube_video_num_id" json:"peertube_video_num_id"`
	PeerTubeVideoShortUUID string    `bson:"peertube_video_short_uuid" json:"peertube_video_short_uuid"`
	Status                 string    `bson:"status" json:"status"`
	LastSyncedAt           time.Time `bson:"last_synced_at" json:"last_synced_at"`
	SyncError              *string   `bson:"sync_error,omitempty" json:"sync_error,omitempty"`
	CreatedAt              time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt              time.Time `bson:"updated_at" json:"updated_at"`
}

type PeerTubeVideoPrivacy int

const (
	PTPublic   PeerTubeVideoPrivacy = 1
	PTUnlisted PeerTubeVideoPrivacy = 2
	PTPrivate  PeerTubeVideoPrivacy = 3
	PTInternal PeerTubeVideoPrivacy = 4
	PTPassword PeerTubeVideoPrivacy = 5
)

type PeerTubeListVideosParams struct {
	Start    int      `json:"start"`
	Count    int      `json:"count"`
	Sort     string   `json:"sort"`
	Search   *string  `json:"search,omitempty"`
	Username *string  `json:"username,omitempty"`
	Privacy  *int     `json:"privacyOneOf,omitempty"`
	Account  *int     `json:"accountId,omitempty"`
	Tags     []string `json:"tagsOneOf,omitempty"`
}

type PeerTubePrivacy struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type PeerTubeVideoItem struct {
	ID                   int             `json:"id"`
	UUID                 string          `json:"uuid"`
	ShortUUID            string          `json:"shortUUID"`
	Name                 string          `json:"name"`
	ThumbnailPath        string          `json:"thumbnailPath"`
	PreviewPath          string          `json:"previewPath"`
	Duration             int             `json:"duration"`
	PublishedAt          time.Time       `json:"publishedAt"`
	UpdatedAt            time.Time       `json:"updatedAt"`
	Privacy              PeerTubePrivacy `json:"privacy"`
	Views                int             `json:"views"`
	Likes                int             `json:"likes"`
	Dislikes             int             `json:"dislikes"`
	TruncatedDescription string          `json:"truncatedDescription"`
}

type PeerTubeListVideosResponse struct {
	Data  []PeerTubeVideoItem `json:"data"`
	Total int                 `json:"total"`
}

type PeerTubeCommentThread struct {
	Comment PeerTubeComment `json:"comment"`
}

type NotifyApproveRequest struct {
	Post        ReelResponse         `json:"post"`
	OwnerID     string               `json:"owner_id"`
	OnlineUsers []string             `json:"online_users"`
	Approver    *PeerTubeUserMapping `json:"approver"`
}

type ApproveReelNotification struct {
	ID         bson.ObjectID      `bson:"_id" json:"_id"`
	ReelID     string             `json:"reel_id" bson:"reel_id"`
	OwnerID    string             `json:"owner_id" bson:"owner_id"`
	ApproverID string             `json:"approver_id" bson:"approver_id"`
	Status     NotificationStatus `json:"status" bson:"status"`
	SentAt     time.Time          `json:"sent_at" bson:"sent_at"`
	CreatedAt  time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at" bson:"updated_at"`
}

type PeerTubeComment struct {
	ID           int        `json:"id"`
	URL          string     `json:"url"`
	Text         string     `json:"text"`
	ThreadID     int        `json:"threadId,omitempty"`
	InReplyToID  int        `json:"inReplyToCommentId,omitempty"`
	Account      Account    `json:"account"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	TotalReplies int        `json:"totalReplies,omitempty"`
	DeletedAt    *time.Time `json:"deletedAt,omitempty"`
	IsDeleted    bool       `json:"isDeleted"`
}

type SingleCommentThread struct {
	Comment  PeerTubeComment       `json:"comment"`
	Children []SingleCommentThread `json:"children"`
	Total    int                   `json:"total"`
}

type PeerTubeCommentThreadOnlyResponse struct {
	Data                    []PeerTubeComment `json:"data"`
	Total                   int               `json:"total"`
	TotalNotDeletedComments int               `json:"totalNotDeletedComments"`
}

type PeerTubeCommentThreadResponse struct {
	Comment  PeerTubeComment       `json:"comment"`
	Children []SingleCommentThread `json:"children"`
	Total    int                   `json:"total"`
}

type CreatePeerTubeCommentRequest struct {
	Text        string `json:"text" binding:"required"`
	InReplyToID *int   `json:"inReplyToCommentId,omitempty"`
}

type UpdateUserRequest struct {
	Role int `json:"role" binding:"required"`
}

type UpdatePeerTubeCommentRequest struct {
	Text string `json:"text" binding:"required"`
}

type PeerTubeFlattenedComment struct {
	Comment PeerTubeComment   `json:"comment"`
	Replies []PeerTubeComment `json:"replies"`
}

type PeerTubeFlattenedCommentsResponse struct {
	Comments   []PeerTubeFlattenedComment `json:"comments"`
	AccountIds []int                      `json:"account_ids"`
	Total      int                        `json:"total"`
}

type PeerTubeServerStats struct {
	TotalViews    int64 `json:"totalLocalVideoViews"`
	TotalVideos   int64 `json:"totalVideos"`
	TotalUsers    int64 `json:"totalUsers"`
	TotalComments int64 `json:"totalComments"`
}
