package types

import "github.com/google/uuid"

type NotificationData struct {
	Body         any       `json:"body"`
	Locale       string    `json:"locale"`
	Status       string    `json:"status"`
	SubscriberId uuid.UUID `json:"subscriberId"`
	Title        string    `json:"title"`
}

type PresenceData struct {
	Client string `json:"client"`
	User   string `json:"user"`
}

type UsersOnlineRes struct {
	Users []string `json:"users"`
}
