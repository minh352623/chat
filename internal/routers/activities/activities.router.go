package activities

import (
	acts "ecom/internal/controller/activities"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ActivitiesRouter struct{}

func (ar *ActivitiesRouter) InitActivitiesRouter(Router *gin.RouterGroup) {
	activities := Router.Group("activities")
	activities.Use(middlewares.JwtAuthMiddleware())
	{
		activities.GET("", acts.Activities.ListActivities)
		activities.GET("/:id", acts.Activities.GetActivityById)
	}
}
