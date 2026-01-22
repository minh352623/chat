package middlewares

import (
	"ecom/internal/service/user"
	"ecom/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type JWTMiddleware struct {
	accountHandler user.ITokenHandler
}

func NewJWTMiddleware() *JWTMiddleware {
	return &JWTMiddleware{
		accountHandler: user.AccountHandler(),
	}
}

func (j *JWTMiddleware) JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.ErrorResponse(c, http.StatusUnauthorized, "Authorization header is required")
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if strings.TrimSpace(token) == "" {
			response.ErrorResponse(c, http.StatusUnauthorized, "Access token is required")
			c.Abort()
			return
		}

		tokenValidation, err := j.accountHandler.ValidateAccessToken(c.Request.Context(), token)
		if err != nil {
			response.ErrorResponse(c, http.StatusUnauthorized, "Invalid token")
			c.Abort()
			return
		}

		if !tokenValidation.Valid {
			response.ErrorResponse(c, http.StatusUnauthorized, "Token is invalid or expired")
			c.Abort()
			return
		}

		c.Set("userID", tokenValidation.UserID)
		c.Set("username", tokenValidation.Username)
		c.Set("token", token)
		c.Set("payload", tokenValidation)

		c.Next()
	}
}

func (j *JWTMiddleware) OptionalJWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if strings.TrimSpace(token) == "" {
			c.Next()
			return
		}

		tokenValidation, err := j.accountHandler.ValidateAccessToken(c.Request.Context(), token)
		if err != nil || !tokenValidation.Valid {
			c.Next()
			return
		}

		c.Set("userID", tokenValidation.UserID)
		c.Set("username", tokenValidation.Username)
		c.Set("token", token)
		c.Set("payload", tokenValidation)

		c.Next()
	}
}

func GetUserID(c *gin.Context) string {
	if userID, exists := c.Get("userID"); exists {
		return userID.(string)
	}
	return ""
}

func GetUsername(c *gin.Context) string {
	if username, exists := c.Get("username"); exists {
		return username.(string)
	}
	return ""
}

func GetToken(c *gin.Context) string {
	if token, exists := c.Get("token"); exists {
		return token.(string)
	}
	return ""
}

func IsAuthenticated(c *gin.Context) bool {
	return GetUserID(c) != ""
}
