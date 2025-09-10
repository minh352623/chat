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
	"go.uber.org/zap"
)

type LevelQueue string

var numQueues = 30

const (
	LevelQueueLow    LevelQueue = "low"
	LevelQueueMedium LevelQueue = "medium"
	LevelQueueHigh   LevelQueue = "high"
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

// func hashRoomID(roomID string) uint32 {
// 	h := fnv.New32a()
// 	h.Write([]byte(roomID))
// 	return h.Sum32()
// }
// func getQueueIndex(roomID string, numQueues int) int {
// 	hash := hashRoomID(roomID)
// 	return int(hash % uint32(numQueues))
// }

// hash-based queue assignment với consistent hashing
func (n *natsImpl) Subscribe(ctx context.Context, topic string, callback func(ctx context.Context, data vo.SendMessageReq) error) error {
	global.Logger.Info("Subscribe", zap.Any("topic", topic))
	global.Nats.QueueSubscribe(topic, "chat", func(m *nats_server.Msg) {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					global.Logger.Error("error", zap.Any("error", r))
				}
			}()
			var data vo.SendMessageReq
			err := json.Unmarshal(m.Data, &data)
			if err != nil {
				global.Logger.Error("errorQueueSubscribe", zap.Any("error", err))
			}
			callback(ctx, data)
		}()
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
