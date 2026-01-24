package search

import (
	"ecom/internal/model"
	searchHistory "ecom/internal/service/search"
	"ecom/pkg/response"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var Search = new(Controller)

type Controller struct{}

func NewSearchController() *Controller {
	return &Controller{}
}

// MySearchHistory godoc
// @Summary Get user's search history
// @Description Get paginated search history for the authenticated user
// @Tags User - Search History
// @Accept json
// @Produce json
// @Param type query string false "Filter by search type" Enums(reel)
// @Param cursor query string false "Filter by cursor"
// @Param limit query int false "Limit" default(10) minimum(1) maximum(100)
// @Param api_key query string true "Api key"
// @Success 200 {object} model.SearchHistoryCursorResponse
// @Router /search-history/me [get]
func (c *Controller) MySearchHistory(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	searchType := ctx.Query("type")
	cursor := ctx.Query("cursor")
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)

	var searchTypePtr *model.SearchHistoryType
	if searchType != "" {
		st := model.SearchHistoryType(searchType)
		searchTypePtr = &st
	}

	history, nextCursor, err := searchHistory.SearchHistoryService().CursorSearchHistory(
		ctx.Request.Context(),
		userID,
		searchTypePtr,
		&cursor,
		int(limit),
	)

	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get search history")
		return
	}

	hasNext := nextCursor != ""

	items := make([]model.SearchHistoryResponse, 0, len(history))
	for _, h := range history {
		items = append(items, model.SearchHistoryResponse{
			ID:        h.ID.Hex(),
			Query:     h.Query,
			Type:      h.SearchType,
			Metadata:  h.Metadata,
			CreatedAt: h.CreatedAt,
		})
	}

	response.SuccessResponse(ctx, http.StatusOK, model.SearchHistoryCursorResponse{
		History: items,
		Total:   int64(len(items)),
		HasNext: hasNext,
		Cursor:  nextCursor,
	})
}

// GetSearchHistory godoc
// @Summary Get user's search history
// @Description Get paginated search history for the authenticated user
// @Tags User - Search History
// @Accept json
// @Produce json
// @Param type query string false "Filter by search type" Enums(reel)
// @Param from query string false "Filter by start date (RFC3339 format)"
// @Param to query string false "Filter by end date (RFC3339 format)"
// @Param page query int false "Page number" default(1) minimum(1)
// @Param size query int false "Page size" default(10) minimum(1) maximum(100)
// @Param api_key query string true "Api key"
// @Success 200 {object} model.SearchHistoryListResponse
// @Router /search-history [get]
func (c *Controller) GetSearchHistory(ctx *gin.Context) {
	userID := ctx.GetString("user_id") // Assuming user ID is set in context by auth middleware

	searchType := ctx.Query("type")
	fromDateStr := ctx.Query("from")
	toDateStr := ctx.Query("to")
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	size, _ := strconv.ParseInt(ctx.DefaultQuery("size", "10"), 10, 64)

	var fromDate, toDate *time.Time
	if fromDateStr != "" {
		if t, err := time.Parse(time.RFC3339, fromDateStr); err == nil {
			fromDate = &t
		}
	}
	if toDateStr != "" {
		if t, err := time.Parse(time.RFC3339, toDateStr); err == nil {
			toDate = &t
		}
	}

	var searchTypePtr *model.SearchHistoryType
	if searchType != "" {
		st := model.SearchHistoryType(searchType)
		searchTypePtr = &st
	}

	history, total, err := searchHistory.SearchHistoryService().GetSearchHistory(
		ctx.Request.Context(),
		userID,
		searchTypePtr,
		fromDate,
		toDate,
		page,
		size,
	)

	fmt.Print(err)

	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get search history")
		return
	}

	items := make([]model.SearchHistoryResponse, 0, len(history))
	for _, h := range history {
		items = append(items, model.SearchHistoryResponse{
			ID:        h.ID.Hex(),
			Query:     h.Query,
			Type:      h.SearchType,
			Metadata:  h.Metadata,
			CreatedAt: h.CreatedAt,
		})
	}

	response.SuccessResponse(ctx, http.StatusOK, model.SearchHistoryListResponse{
		Data:  items,
		Total: total,
		Page:  page,
		Size:  int64(len(items)),
	})
}

// DeleteSearchHistory godoc
// @Summary Delete a search history item
// @Description Delete a specific search history item for the authenticated user
// @Tags User - Search History
// @Accept json
// @Produce json
// @Param id path string true "Search history ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} model.SearchHistoryResponse
// @Router /search-history/{id} [delete]
func (c *Controller) DeleteSearchHistory(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	id := ctx.Param("id")

	searchItem, err := searchHistory.SearchHistoryService().GetSearchHistoryByID(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get search history")
		return
	}
	if err := searchHistory.SearchHistoryService().DeleteSearchHistory(ctx.Request.Context(), id, userID); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete search history")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, model.SearchHistoryResponse{
		ID:        id,
		Query:     searchItem.Query,
		Type:      searchItem.SearchType,
		Metadata:  searchItem.Metadata,
		CreatedAt: searchItem.CreatedAt,
	})
}

// ClearSearchHistory godoc
// @Summary Clear all search history
// @Description Delete all search history for the authenticated user
// @Tags User - Search History
// @Accept json
// @Produce json
// @Success 200 "Search Deleted"
// @Router /search-history [delete]
func (c *Controller) ClearSearchHistory(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	if err := searchHistory.SearchHistoryService().ClearSearchHistory(ctx.Request.Context(), userID); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to clear search history")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, "Search history cleared")
}

// RecordSearch godoc
// @Summary Record a search
// @Description Record a search query in the user's search history
// @Tags User - Search History
// @Accept json
// @Produce json
// @Param request body model.RecordSearchRequest true "Search details"
// @Success 201 "Created"
// @Router /search-history [post]
func (c *Controller) RecordSearch(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	var req model.RecordSearchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request")
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	if err := searchHistory.SearchHistoryService().SearchWithRecommendations(
		ctx.Request.Context(),
		userID,
		req.Query,
		req.Type,
		req.Metadata,
		apiKey,
	); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to record search")
		return
	}

	ctx.Status(http.StatusCreated)
}
