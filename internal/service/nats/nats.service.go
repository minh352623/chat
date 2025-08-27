package nats

import (
	"context"
)

type (
	INatsService interface {
		Publish(ctx context.Context, topic string, data map[string]interface{}) error
		Subscribe(ctx context.Context, topic string, callback func(ctx context.Context, data map[string]interface{}) error) error
	}
)
