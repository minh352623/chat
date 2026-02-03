package model

import (
	"time"
)

type LogStatus string

const (
	LogStatusSuccess LogStatus = "success"
	LogStatusFailed  LogStatus = "failed"
)

type Log struct {
	ID        string      `json:"id" bson:"_id"`
	Who       string      `json:"who" bson:"who"`
	Email     string      `json:"email" bson:"email"`
	IPAddress string      `json:"ip_address" bson:"ip_address"`
	Action    LogActions  `json:"action" bson:"action"`
	Status    LogStatus   `json:"status" bson:"status"`
	Before    interface{} `json:"before" bson:"before"`
	After     interface{} `json:"after" bson:"after"`
	Reason    *string     `json:"reason" bson:"reason" binding:"omitempty"`
	CreatedAt time.Time   `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time   `json:"updated_at" bson:"updated_at"`
}
