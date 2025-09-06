package impl

import (
	"context"
	"ecom/global"
	"encoding/json"
	"errors"
	"fmt"

	nats "ecom/internal/service/nats"
	"ecom/internal/vo"

	nats_server "github.com/nats-io/nats.go"
)

type natsImpl struct {
}

func NewNatsImpl() nats.INatsService {
	return &natsImpl{}
}

func (n *natsImpl) Publish(ctx context.Context, topic string, data vo.SendMessageReq) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	global.Nats.Publish(topic, jsonData)
	return nil
}

func (n *natsImpl) Subscribe(ctx context.Context, topic string, callback func(ctx context.Context, data vo.SendMessageReq) error) error {
	global.Nats.QueueSubscribe(topic, "chat", func(m *nats_server.Msg) {
		var data vo.SendMessageReq
		err := json.Unmarshal(m.Data, &data)
		if err != nil {
			return
		}
		callback(ctx, data)
	})
	return nil
}

func (n *natsImpl) HealthCheck(ctx context.Context) error {
	if global.Nats == nil {
		return errors.New("NATS connection is nil")
	}

	if !global.Nats.IsConnected() {
		return errors.New("NATS is not connected")
	}

	// Test publish/subscribe functionality
	testSubject := "health.check.test"
	testData := []byte("health check test")

	// Try to publish a test message
	err := global.Nats.Publish(testSubject, testData)
	if err != nil {
		return fmt.Errorf("failed to publish test message: %w", err)
	}

	// Flush to ensure message is sent
	err = global.Nats.Flush()
	if err != nil {
		return fmt.Errorf("failed to flush NATS connection: %w", err)
	}

	return nil
}
