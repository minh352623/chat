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

	// Reel schedule actions
	LogActionCreateReelSchedule      LogActions = "create_reel_schedule"
	LogActionUpdateReelSchedule      LogActions = "update_reel_schedule"
	LogActionDeleteReelSchedule      LogActions = "delete_reel_schedule"
	LogActionPublishReelFromSchedule LogActions = "publish_reel_from_schedule"
)
