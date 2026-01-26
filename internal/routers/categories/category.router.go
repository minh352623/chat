package categories

import (
	"ecom/internal/controller/categories"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type CategoryRouter struct{}

func (category *CategoryRouter) InitCategoryRouter(Router *gin.RouterGroup) {
	reelRouter := Router.Group("categories/dashboard")
	reelRouter.Use(middlewares.JWTAuth())
	{
		reelRouter.GET("", categories.Category.Categories)
	}
}
