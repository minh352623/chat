package model

import "time"

type ChatRoomUser struct {
	ID              string    `json:"id" bson:"_id"`
	ChatRoomID      string    `json:"chat_room_id" bson:"chat_room_id"`
	UserID          string    `json:"user_id" bson:"user_id"`
	ApiKey          string    `json:"api_key" bson:"api_key"`
	MessageNewCount int       `json:"message_new_count" bson:"message_new_count"`
	CreatedAt       time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" bson:"updated_at"`
}
