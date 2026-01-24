package setting

import (
	"ecom/internal/service/application"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApplicationController struct{}

var Application = new(ApplicationController)

// @Summary Get application info
// @Description Get application info
// @Tags Dashboard - Settings
// @Accept json
// @Produce json
// @Router /settings/application-by-key [get]
// @Param key query string true "Key"
func (c *ApplicationController) GetApplicationByKey(ctx *gin.Context) {
	key := ctx.Query("key")
	if key == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Key is required")
		return
	}
	codeResult, applicationInfo, err := application.ApplicationInfo().GetApplicationByKey(ctx, key)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, codeResult, applicationInfo)
}
