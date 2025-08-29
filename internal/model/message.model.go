package model

import "time"

type Message struct {
	ID                 string    `json:"id" bson:"_id"`
	RoomID             string    `json:"room_id" bson:"room_id"`
	SenderID           string    `json:"sender_id" bson:"sender_id"`
	Content            string    `json:"content" bson:"content"`
	Type               string    `json:"type" bson:"type"`
	ParticipantsReaded []string  `json:"participants_readed" bson:"participants_readed"`
	CreatedAt          time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" bson:"updated_at"`
	Timestamp          time.Time `json:"timestamp" bson:"timestamp"`
}
