package initialize

import (
	"ecom/global"
	"ecom/internal/messaging"
	"fmt"
)

// swagger embed files

func Run() {
	LoadConfig()
	initLogger()
	InitMongoDB()
	InitCollection()
	SeedPermissionsAndRoles()
	initSecurity()
	InitRedisSentinel()
	InitServiceInterface()
	InitNats()
	messaging.SubscriberNats()

	r := InitRouter()
	go checkNatsConnection()
	port := global.Config.Server.Port
	fmt.Println("port", port)
	go SendUserOnlineToChannel()
	r.Run(":" + port)
}
