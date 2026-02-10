package domain

import "errors"

var (
	ErrReportPending   = errors.New("REPORT_PENDING_REVIEW")
	ErrMessageNotFound = errors.New("MESSAGE_NOT_FOUND")
)
