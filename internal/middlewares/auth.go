package middlewares

import (
	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return NewJWTMiddleware().JWTAuthMiddleware()
}

func OptionalJWTAuth() gin.HandlerFunc {
	return NewJWTMiddleware().OptionalJWTAuthMiddleware()
}
