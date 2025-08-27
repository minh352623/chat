package types

import "github.com/google/uuid"

type NotificationData struct {
	Body         any       `json:"body"`
	Locale       string    `json:"locale"`
	Status       string    `json:"status"`
	SubscriberId uuid.UUID `json:"subscriberId"`
	Title        string    `json:"title"`
}
