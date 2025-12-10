package search

import (
	"ecom/internal/controller/search"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type SearchRouter struct{}

func (sr *SearchRouter) InitSearchHistoryRoutes(Router *gin.RouterGroup) {
	searchHistoryRouter := Router.Group("search-history")
	searchHistoryRouter.Use(middlewares.JwtAuthMiddleware())
	{
		searchHistoryRouter.GET("", search.Search.GetSearchHistory)
		searchHistoryRouter.POST("", search.Search.RecordSearch)
		searchHistoryRouter.DELETE("", search.Search.ClearSearchHistory)
		searchHistoryRouter.DELETE("/:id", search.Search.DeleteSearchHistory)
		searchHistoryRouter.GET("/me", search.Search.MySearchHistory)
	}
}
