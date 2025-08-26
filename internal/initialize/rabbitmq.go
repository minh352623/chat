package initialize

import (
	"ecom/global"
	"ecom/internal/wire"
	"ecom/pkg/rabbitmq"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

func InitRabbitMQ() {
	connectUrl := fmt.Sprintf("amqp://%s:%s@%s:%d/", global.Config.RabbitMQ.User, global.Config.RabbitMQ.Password, global.Config.RabbitMQ.Host, global.Config.RabbitMQ.Port)
	fmt.Println("connectUrl", connectUrl)
	conn, err := amqp.DialConfig(connectUrl, amqp.Config{
		Heartbeat: 10 * time.Second,
	})
	if err != nil {
		global.Logger.Error("Failed to connect to RabbitMQ", zap.Error(err))
		panic(err)
	}

	channel, err := conn.Channel()
	if err != nil {
		global.Logger.Error("Failed to open a channel", zap.Error(err))
		panic(err)
	}

	global.RabbitMQManager = &rabbitmq.QueueManager{
		Conn:    conn,
		Channel: channel,
		Queues:  make(map[string]amqp.Queue),
	}

	exchangeArray := []string{}
	queueArray := []string{}

	for _, exchange := range exchangeArray {
		global.RabbitMQManager.DeclareExchange(exchange, "x-consistent-hash")
	}
	for _, queue := range queueArray {
		global.RabbitMQManager.DeclareQueue(queue)
	}

	// Bind queues to exchange
	for index, queue := range queueArray {
		err = global.RabbitMQManager.BindQueue(queue, exchangeArray[index])
		if err != nil {
			global.Logger.Error("Failed to bind queue to exchange", zap.Error(err))
			panic(err)
		}
	}

	fmt.Println("Connected to RabbitMQ successfully")
}

// monitorRabbitMQConnection monitors the RabbitMQ connection and attempts to reconnect if needed
func monitorRabbitMQConnection() {
	if !global.RabbitMQManager.IsConnected() || global.RabbitMQManager.Conn.IsClosed() {
		global.Logger.Warn("RabbitMQ connection lost, attempting to reconnect...")

		InitRabbitMQ()
		consumeMessage, err := wire.InitializeConsumeHandler()
		if err != nil {
			global.Logger.Error("Failed to initialize consume message", zap.Error(err))
			return
		}
		consumeMessage.RegisterConsumers()

		global.Logger.Info("Successfully reconnected to RabbitMQ")
	}
}

func check() {
	for {
		time.Sleep(time.Duration(10) * time.Second)
		log.Printf("rabbitmq connected: %v", !global.RabbitMQManager.Conn.IsClosed())
		monitorRabbitMQConnection()
	}
}
