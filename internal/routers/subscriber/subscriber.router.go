package subscriber

import (
	"ecom/internal/controller/subscriber"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type SubscriberRouter struct{}

func (urr *SubscriberRouter) InitSubscriberRouter(Router *gin.RouterGroup) {
	subscriberRouter := Router.Group("subscriber")
	subscriberRouter.Use(middlewares.BasicAuthMiddleware())
	{
		subscriberRouter.POST("", subscriber.Subscriber.CreateSubscriber)
		subscriberRouter.GET("", subscriber.Subscriber.GetSubscriberByFilters)
		subscriberRouter.GET("/:id", subscriber.Subscriber.GetSubscriberByID)
		subscriberRouter.PUT("/:id", subscriber.Subscriber.UpdateSubscriber)
		subscriberRouter.DELETE("/:id", subscriber.Subscriber.DeleteSubscriber)
		subscriberRouter.GET("/user/:user_id", subscriber.Subscriber.GetSubscriberByUserID)
		subscriberRouter.GET("/stats/:user_id", subscriber.Subscriber.GetSubscriberStatistics)
	}
}
