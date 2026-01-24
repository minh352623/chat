package application

import (
	"ecom/internal/controller/application"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ApplicationRouter struct{}

func (ar *ApplicationRouter) InitApplicationRouter(Router *gin.RouterGroup) {
	platformRouter := Router.Group("platform/dashboard")
	platformRouter.Use(middlewares.JWTAuth())
	{
		platformRouter.GET("/applications", application.Application.GetApplications)
		platformRouter.GET("/applications/:key", application.Application.GetApplicationByKey)
	}
}
