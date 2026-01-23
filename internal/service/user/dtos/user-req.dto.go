package dtos

import (
	"errors"
	"strings"
)

type RegisterDTO struct {
	Username  string      `json:"username" binding:"required"`
	Password  string      `json:"password" binding:"required"`
	Email     string      `json:"email" binding:"required,email"`
	FirstName string      `json:"firstName" binding:"required"`
	LastName  string      `json:"lastName" binding:"required"`
	Gender    *GenderEnum `json:"gender" binding:"omitempty,oneof=male female other"`
	//Provider  string      `json:"provider" binding:"required"`
}

type UpdateProfileDTO struct {
	FirstName *string     `json:"firstName" binding:"omitempty"`
	LastName  *string     `json:"lastName" binding:"omitempty"`
	Avatar    *string     `json:"avatar" binding:"omitempty"`
	Gender    *GenderEnum `json:"gender" binding:"omitempty,oneof=male female other"`
}

func (r *RegisterDTO) Validate() error {
	if strings.TrimSpace(r.Username) == "" {
		return errors.New("username is required")
	}
	if len(r.Username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if strings.TrimSpace(r.Password) == "" {
		return errors.New("password is required")
	}
	if len(r.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	if strings.TrimSpace(r.Email) == "" {
		return errors.New("email is required")
	}
	if strings.TrimSpace(r.FirstName) == "" {
		return errors.New("first name is required")
	}
	if strings.TrimSpace(r.LastName) == "" {
		return errors.New("last name is required")
	}
	return nil
}

func (u *UpdateProfileDTO) Validate() error {
	if u.FirstName != nil && strings.TrimSpace(*u.FirstName) == "" {
		return errors.New("first name cannot be empty")
	}
	if u.LastName != nil && strings.TrimSpace(*u.LastName) == "" {
		return errors.New("last name cannot be empty")
	}
	return nil
}
