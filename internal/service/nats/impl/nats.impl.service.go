package impl

import (
	"context"
	"ecom/global"
	"encoding/json"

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
