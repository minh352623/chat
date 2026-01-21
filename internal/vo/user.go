package vo

import (
	"ecom/internal/model"
	"time"

	"github.com/google/uuid"
)

type UserDto struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Code          *string    `json:"code"`
	ExternalID    *string    `json:"external_id"`
	Dob           *time.Time `json:"dob"`
	Phone         *string    `json:"phone"`
	WalletAddress string     `json:"wallet_address"`
	RoleID        uuid.UUID  `json:"role_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Gender        *string    `json:"gender"`
	Avatar        string     `json:"avatar"`
	ClassSlug     *string    `json:"class_slug"`
	CohortSlug    *string    `json:"cohort_slug"`
	Cohort        *CohortDto `json:"cohort"`
	Class         *ClassDto  `json:"class"`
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

type CohortDto struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	StartYear   int32      `json:"start_year"`
	EndYear     *int32     `json:"end_year"`
	Description *string    `json:"description"`
	DateCreated time.Time  `json:"date_created"`
	DateUpdated *time.Time `json:"date_updated"`
}

type ClassDto struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	CourseYear  int64      `json:"course_year"`
	MajorID     uuid.UUID  `json:"major_id"`
	DateCreated time.Time  `json:"date_created"`
	DateUpdated *time.Time `json:"date_updated"`
	Major       *MajorDto  `json:"major"`
}
type MajorDto struct {
	ID           uuid.UUID      `json:"id"`
	Name         string         `json:"name"`
	Code         string         `json:"code"`
	DepartmentID uuid.UUID      `json:"department_id"`
	DateCreated  time.Time      `json:"date_created"`
	DateUpdated  *time.Time     `json:"date_updated"`
	Department   *DepartmentDto `json:"department"`
}

type DepartmentDto struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Code        string     `json:"code"`
	DateCreated time.Time  `json:"date_created"`
	DateUpdated *time.Time `json:"date_updated"`
}

type UsersPaginationResponse struct {
	Pagination model.PaginationResponse `json:"pagination"`
	Users      []UserDto                `json:"users"`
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
