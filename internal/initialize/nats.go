package initialize

import (
	"ecom/global"
	"ecom/internal/messaging"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func InitNats() {
	nc, err := nats.Connect(global.Config.Nats.URL, nats.DisconnectHandler(func(nc *nats.Conn) {
		log.Println("Nats disconnected")
	}), nats.ReconnectHandler(func(nc *nats.Conn) {
		log.Println("Nats reconnected")
	}), nats.ClosedHandler(func(nc *nats.Conn) {
		log.Println("Nats closed")
		// reconnect
	}))
	if err != nil {
		panic(err)
	}
	global.Nats = nc
	log.Println("Nats connected")
}
func monitorNatsConnection() {
	if !global.Nats.IsConnected() {
		global.Logger.Info("nats disconnected, reconnecting...")
		InitNats()
		// subscribe
		messaging.SubscriberNats()
	}
}
func checkNatsConnection() {
	for {
		time.Sleep(time.Duration(10) * time.Second)
		log.Printf("nats connected: %v", global.Nats.IsConnected())
		monitorNatsConnection()
	}
}
