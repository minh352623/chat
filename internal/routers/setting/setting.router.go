package setting

import (
	"ecom/internal/controller/setting"

	"github.com/gin-gonic/gin"
)

type SettingRouter struct{}

func (ur *SettingRouter) InitSettingRouter(Router *gin.RouterGroup) {
	settingRouter := Router.Group("settings")
	{
		settingRouter.GET("/application-by-key", setting.Application.GetApplicationByKey)
		settingRouter.POST("/cache-refresh-trigger", setting.CacheRefreshTrigger.TriggerCacheRefresh)
	}
}
