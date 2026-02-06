package dtos

import (
	"ecom/internal/model"
	"time"
)

type GenderEnum string

var (
	GenderMale   GenderEnum = "male"
	GenderFemale GenderEnum = "female"
	GenderOther  GenderEnum = "other"
)

type RoleEnum string

var (
	RoleAdmin RoleEnum = "admin"
	RoleUser  RoleEnum = "user"
)

type UserBaseInfo struct {
	ID       string  `bson:"_id" json:"id"`
	Username string  `bson:"username" json:"username"`
	Password string  `bson:"password" json:"-"`
	Email    string  `bson:"email" json:"email"`
	SSOId    *string `bson:"sso_id" json:"ssoId,omitempty"`
	//Provider  *string    `bson:"provider" json:"provider,omitempty"`
	IsDeleted   bool        `bson:"is_deleted" json:"isDeleted"`
	RoleID      *string     `bson:"role_id" json:"roleId,omitempty"`
	Avatar      string      `bson:"avatar" json:"avatar,omitempty"`
	FirstName   string      `bson:"first_name" json:"firstName"`
	LastName    string      `bson:"last_name" json:"lastName"`
	Gender      GenderEnum  `bson:"gender" json:"gender"`
	CreatedAt   time.Time   `bson:"created_at" json:"createdAt"`
	UpdatedAt   time.Time   `bson:"updated_at" json:"updatedAt"`
	Permissions []string    `bson:"permissions,omitempty" json:"permissions,omitempty"`
	Role        *model.Role `bson:"role,omitempty" json:"role,omitempty"`
}

type RegisterResDTO struct {
	UserBaseInfo
	TokenResponseDTO
}
