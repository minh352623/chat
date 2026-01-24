package setting

import (
	"ecom/internal/service/cache_refresh_trigger"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var CacheRefreshTrigger = new(CacheRefreshTriggerController)

type CacheRefreshTriggerController struct {
}

// Trigger cache refresh documentation
// @Summary Trigger cache refresh
// @Description Trigger cache refresh
// @Tags Dashboard - Settings
// @Accept json
// @Produce json
// @Router /settings/cache-refresh-trigger [post]
// @Param body body vo.TriggerCacheRefreshRequest true "Trigger cache refresh request"
func (c *CacheRefreshTriggerController) TriggerCacheRefresh(ctx *gin.Context) {
	// unmarshal body

	var req vo.TriggerCacheRefreshRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	err := cache_refresh_trigger.CacheRefreshTrigger().TriggerCacheRefresh(ctx, req.Collection)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, nil)
}
