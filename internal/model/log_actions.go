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
)
