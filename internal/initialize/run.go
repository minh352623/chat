package initialize

import (
	"ecom/global"
	"ecom/internal/wire"
	"fmt"

	"go.uber.org/zap"
)

// swagger embed files

func Run() {
	LoadConfig()
	initLogger()
	InitMongoDB()
	InitCollection()
	initSecurity()
	InitServiceInterface()
	InitRedisSentinel()
	// InitRabbitMQ()
	consumeMessage, err := wire.InitializeConsumeHandler()
	if err != nil {
		global.Logger.Error("Failed to initialize consume message", zap.Error(err))
		return
	}
	consumeMessage.RegisterConsumers()
	InitNats()
	r := InitRouter()
	// go check()

	port := global.Config.Server.Port
	fmt.Println("port", port)
	r.Run(":" + port)

}
