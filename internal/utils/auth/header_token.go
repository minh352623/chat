package auth

import (
	"ecom/internal/model"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// Extracts the token from the Authorization header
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
