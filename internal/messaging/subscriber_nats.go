package messaging

import (
	"context"
	"ecom/global"
	"ecom/internal/service/chat"
	"ecom/internal/service/nats"
	"ecom/internal/vo"

	"go.uber.org/zap"
)

func SubscriberNats() {
	nats.NatsService().Subscribe(context.Background(), "chat.room.*", func(ctx context.Context, data vo.SendMessageReq) error {
		global.Logger.Info("dataSubscribe", zap.Any("data", data))
		chat.ChatHandle().HandleMessage(ctx, data)
		return nil
	})
}
