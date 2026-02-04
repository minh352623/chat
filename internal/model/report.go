package model

import "time"

const (
	MessageReportStatusPending  = "pending"
	MessageReportStatusResolved = "resolved"
	MessageReportStatusRejected = "rejected"
)

type ReportMessage struct {
	ID         string    `json:"id" bson:"_id"`
	MessageID  string    `json:"message_id" bson:"message_id"`
	RoomID     string    `json:"room_id" bson:"room_id"`
	ReporterID string    `json:"reporter_id" bson:"reporter_id"`
	Reason     string    `json:"reason" bson:"reason"`
	Status     string    `json:"status" bson:"status"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" bson:"updated_at"`
}
