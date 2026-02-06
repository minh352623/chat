package model

type LogActions string

// Log action constants
const (
	LogActionCreateReel        LogActions = "create_reel"
	LogActionApproveReel       LogActions = "approve_reel"
	LogActionRejectReel        LogActions = "reject_reel"
	LogActionApproveReelsBatch LogActions = "approve_reels_batch"
	LogActionRejectReelsBatch  LogActions = "reject_reels_batch"
	LogActionUpdateReelsStatus LogActions = "update_reels_status"
	LogActionPublishedReelsS   LogActions = "published_reels"

	// Reel schedule actions
	LogActionCreateReelSchedule       LogActions = "create_reel_schedule"
	LogActionCreateReelSchedulesBatch LogActions = "create_reel_schedules_batch"
	LogActionCreateReelImportsBatch   LogActions = "create_reel_imports_batch"
	LogActionCreateReelFromImport     LogActions = "create_reel_from_import"
	LogActionUpdateReelSchedule       LogActions = "update_reel_schedule"
	LogActionDeleteReelSchedule       LogActions = "delete_reel_schedule"
	LogActionPublishReelFromSchedule  LogActions = "publish_reel_from_schedule"

	// Video report actions
	LogActionCreateVideoReport                LogActions = "create_video_report"
	LogActionUpdateVideoHiddenStatus          LogActions = "update_video_hidden_status"
	LogActionUpdateMultipleVideosHiddenStatus LogActions = "update_multiple_videos_hidden_status"
	LogActionUpdateVideoReportStatus          LogActions = "update_video_report_status"

	// Reel interaction actions
	LogActionLikeReel   LogActions = "like_reel"
	LogActionUnlikeReel LogActions = "unlike_reel"

	// Comment actions
	LogActionCreateComment LogActions = "create_comment"
	LogActionDeleteComment LogActions = "delete_comment"

	// Playlist actions
	LogActionCreatePlaylist LogActions = "create_playlist"
	LogActionDeletePlaylist LogActions = "delete_playlist"
	LogActionUpdatePlaylist LogActions = "update_playlist"
)

// LogActionResponse represents a log action with slug and name
type LogActionResponse struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}
