package model

import (
	"time"
)

type Log struct {
	ID        string      `json:"id" bson:"_id"`
	Who       string      `json:"who" bson:"who"`
	Email     string      `json:"email" bson:"email"`
	Action    LogActions  `json:"action" bson:"action"`
	Before    interface{} `json:"before" bson:"before"`
	After     interface{} `json:"after" bson:"after"`
	CreatedAt time.Time   `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time   `json:"updated_at" bson:"updated_at"`
}
