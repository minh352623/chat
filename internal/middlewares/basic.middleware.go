package middlewares

import (
	"ecom/global"

	"github.com/gin-gonic/gin"
)

func BasicAuthMiddleware() gin.HandlerFunc {
	return gin.BasicAuth(gin.Accounts{
		global.Config.BasicAuth.Username: global.Config.BasicAuth.Password,
	})
}
