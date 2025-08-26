package messaging

import (
	"encoding/json"
	"fmt"
	"log"

	"ecom/global"
	"ecom/pkg/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
)

type ConsumeMessage struct {
	rabbitMQManager *rabbitmq.QueueManager
}

func NewConsumeMessage() *ConsumeMessage {
	return &ConsumeMessage{
		rabbitMQManager: global.RabbitMQManager,
	}
}

func (c *ConsumeMessage) marshalBody(response rabbitmq.QueueResponse) []byte {
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to marshal response: %v\n", err)
		return []byte("{}")
	}
	return jsonResponse
}

type BodyMessage struct {
	Data   interface{} `json:"data"`
	Action string      `json:"action"`
	UserID string      `json:"user_id"`
}

func (c *ConsumeMessage) RegisterConsumers() {
	fmt.Println("RegisterConsumers")

}

// Helper function to send response
func (c *ConsumeMessage) sendResponse(msg amqp.Delivery, response rabbitmq.QueueResponse) {
	if msg.ReplyTo != "" {
		c.rabbitMQManager.Channel.Publish(
			"",
			msg.ReplyTo,
			false,
			false,
			amqp.Publishing{
				ContentType:   "text/plain",
				CorrelationId: msg.CorrelationId,
				Body:          c.marshalBody(response),
			},
		)
	}
}
