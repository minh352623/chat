package auth

import (
	"ecom/internal/model"
	"ecom/internal/service/user/dtos"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ExtractBearerToken Extracts the token from the Authorization header
func ExtractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(authHeader, "Bearer") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}
	return ""
}

func BindUserInfo(c *gin.Context) (*model.JwtPayloadKc, error) {
	// Get payload from context
	payload, exists := c.Get("payload")
	if !exists {
		return nil, fmt.Errorf("invalid payload")
	}

	// Type assertion for JwtPayloadKc
	userInfo, ok := payload.(model.JwtPayloadKc)
	if !ok {
		return nil, fmt.Errorf("invalid token payload")
	}

	return &userInfo, nil
}

// BindInternalUser extracts internal user payload from context
func BindInternalUser(c *gin.Context) (*model.JwtPayloadKc, error) {
	payload, exists := c.Get("payload")
	if !exists {
		return nil, fmt.Errorf("invalid payload")
	}

	tokenValidation, ok := payload.(*dtos.TokenValidationDTO)
	if !ok {
		return nil, fmt.Errorf("invalid payload type")
	}

	userInfo := dtos.TokenClaims{
		UserID:     tokenValidation.UserID,
		Username:   tokenValidation.Username,
		Email:      tokenValidation.Email,
		GivenName:  tokenValidation.GivenName,
		FamilyName: tokenValidation.FamilyName,
		TokenType:  tokenValidation.TokenType,
		IssuedAt:   tokenValidation.IssuedAt,
		ExpiresAt:  tokenValidation.ExpiresAt,
	}

	return &model.JwtPayloadKc{
		Sub:               uuid.MustParse(userInfo.UserID),
		Email:             userInfo.Email,
		GivenName:         userInfo.GivenName,
		FamilyName:        userInfo.FamilyName,
		PreferredUsername: userInfo.Username,
	}, nil
}
