package nats

import (
	"context"
	"ecom/internal/vo"
)

type (
	INatsService interface {
		Publish(ctx context.Context, topic string, data vo.SendMessageReq) error
		Subscribe(ctx context.Context, topic string, callback func(ctx context.Context, data vo.SendMessageReq) error) error
	}
)

var (
	localNatsService INatsService
)

func InitNatsService(natsService INatsService) {
	localNatsService = natsService
}

func NatsService() INatsService {
	return localNatsService
}
