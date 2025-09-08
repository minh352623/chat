package vo

import (
	"time"

	"github.com/google/uuid"
)

type UserDto struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Code          *string    `json:"code"`
	Dob           *time.Time `json:"dob"`
	Phone         *string    `json:"phone"`
	WalletAddress string     `json:"wallet_address"`
	RoleID        uuid.UUID  `json:"role_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Avatar        string     `json:"avatar"`
	ClassSlug     *string    `json:"class_slug"`
	CohortSlug    *string    `json:"cohort_slug"`
	Role          *RoleDto   `json:"role"`
}

type RoleDto struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Logo        string    `json:"logo"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type GetUserComboFilterResponse struct {
	Attribute  UserComboAttribute   `json:"attribute"`
	Conditions []UserComboCondition `json:"conditions"`
	Data       []UserComboData      `json:"data"`
}

type UserComboAttribute struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

type UserComboCondition struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type UserComboData struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
