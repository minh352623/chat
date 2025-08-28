package initialize

import (
	"ecom/global"
	"log"

	"github.com/nats-io/nats.go"
)

func InitNats() {
	nc, err := nats.Connect(global.Config.Nats.URL)
	if err != nil {
		panic(err)
	}
	global.Nats = nc
	log.Println("Nats connected")
}
