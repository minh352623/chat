package dtos

import "time"

type LoginRequestDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type TokenResponseDTO struct {
	AccessToken  string        `json:"accessToken"`
	RefreshToken string        `json:"refreshToken"`
	TokenType    string        `json:"tokenType"`
	ExpiresIn    int64         `json:"expiresIn"`
	User         *UserBaseInfo `json:"user"`
	Email        string        `json:"email"`
	GivenName    string        `json:"givenName"`
	FamilyName   string        `json:"familyName"`
}

type RefreshTokenRequestDTO struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type TokenValidationDTO struct {
	Valid      bool      `json:"valid"`
	UserID     string    `json:"userId,omitempty"`
	Username   string    `json:"username,omitempty"`
	ExpiresAt  time.Time `json:"expiresAt,omitempty"`
	IssuedAt   time.Time `json:"issuedAt,omitempty"`
	TokenType  string    `json:"tokenType"`
	Email      string    `json:"email"`
	GivenName  string    `json:"givenName"`
	FamilyName string    `json:"familyName"`
}

type LogoutRequestDTO struct {
	AccessToken string `json:"accessToken" binding:"required"`
}

type TokenClaims struct {
	UserID     string    `json:"userId"`
	Username   string    `json:"username"`
	IssuedAt   time.Time `json:"iat"`
	ExpiresAt  time.Time `json:"exp"`
	TokenType  string    `json:"tokenType"` // "access" or "refresh"
	Email      string    `json:"email"`
	GivenName  string    `json:"givenName"`
	FamilyName string    `json:"familyName"`
}
