package contacts

import (
	"ecom/internal/controller/contacts"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type ContactsRouter struct{}

func (ur *ContactsRouter) InitContactsRouter(Router *gin.RouterGroup) {

	contactsRouterBearer := Router.Group("contacts")
	contactsRouterBearer.Use(middlewares.JwtAuthMiddleware())
	{
		contactsRouterBearer.GET("", contacts.Contacts.GetAllChannelActive)
		contactsRouterBearer.GET("/paginated", contacts.Contacts.GetChannelPaginated)
		contactsRouterBearer.POST("/save", contacts.Contacts.SaveChannels)
		contactsRouterBearer.GET("/online", contacts.Contacts.GetListUserOnline)
	}
}
