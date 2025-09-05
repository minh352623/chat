package model

import (
	"time"
)

type Log struct {
	ID        string      `json:"id" bson:"_id"`
	Action    string      `json:"action" bson:"action"`
	Data      interface{} `json:"data" bson:"data"`
	CreatedAt time.Time   `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time   `json:"updated_at" bson:"updated_at"`
}
