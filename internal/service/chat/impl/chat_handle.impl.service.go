package impl

import (
	"context"
	"ecom/internal/service/chat"
	"ecom/internal/vo"
)

type chatHandleImpl struct {
}

func NewChatHandleImpl() chat.IChanHandle {
	return &chatHandleImpl{}
}

func (c *chatHandleImpl) SendMessage(ctx context.Context, data vo.SendMessageReq) error {
	return nil
}

func (c *chatHandleImpl) SendMessageByAdmin(ctx context.Context, data vo.SendMessageByAdminReq) error {
	return nil
}
