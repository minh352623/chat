package utils

import (
	"ecom/global"
	"ecom/internal/model"
	"encoding/json"

	"go.uber.org/zap"
)

// CreateLogEntryFromReel creates a log entry with Before and After maps from reel information
func CreateLogEntryFromReel(userInfo model.JwtPayloadKc, action model.LogActions, reelBaseInfo *model.ReelBaseInfo, status model.LogStatus, reason *string) model.Log {
	logEntry := model.Log{
		Who:    userInfo.Sub.String(),
		Action: action,
		Email:  userInfo.Email,
		Before: map[string]interface{}{},
		After:  map[string]interface{}{},
	}

	var reelMap map[string]interface{}
	reelBytes, err := json.Marshal(reelBaseInfo)
	if err != nil {
		global.Logger.Error("Failed to marshal reel info for logging", zap.Error(err))
		return logEntry
	}

	if err := json.Unmarshal(reelBytes, &reelMap); err != nil {
		global.Logger.Error("Failed to unmarshal reel info to map for logging", zap.Error(err))
		return logEntry
	}

	beforeMap := make(map[string]interface{})
	for k, v := range reelMap {
		beforeMap[k] = v
	}
	logEntry.Before = beforeMap

	afterMap := make(map[string]interface{})
	for k, v := range reelMap {
		afterMap[k] = v
	}
	if reason != nil {
		afterMap["reason"] = *reason
	}
	logEntry.After = afterMap

	logEntry.Status = status
	return logEntry
}
