package logs

import (
	"ecom/internal/controller/logs"

	"github.com/gin-gonic/gin"
)

type LogsRouter struct{}

func (ur *LogsRouter) InitLogsRouter(Router *gin.RouterGroup) {
	logsRouterBasic := Router.Group("logs")
	{
		logsRouterBasic.POST("", logs.Log.CreateLog)
		logsRouterBasic.GET("/action", logs.Log.GetLogsByAction)
		logsRouterBasic.GET("", logs.Log.GetLogsPaginated)
		logsRouterBasic.GET("/:id", logs.Log.GetLogByID)
		logsRouterBasic.GET("/actions", logs.Log.GetLogActions)
	}
}
