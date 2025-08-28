package model

import "github.com/google/uuid"

type JwtPayloadKc struct {
	Sid               uuid.UUID `json:"sid"`
	Sub               uuid.UUID `json:"sub"`
	Email             string    `json:"email"`
	GivenName         string    `json:"given_name"`
	FamilyName        string    `json:"family_name"`
	Upn               string    `json:"upn"`
	PreferredUsername string    `json:"preferred_username"`
	RealmAccess       struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}
