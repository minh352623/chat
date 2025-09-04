package channel

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/vo"
)

type (
	IChannelService interface {
		SaveChannels(ctx context.Context, channels vo.SaveChannelsReq) (string, error)
		GetPaginatedChannels(ctx context.Context, req *vo.ChannelsReq) (*vo.ChannelsRes, error)
		GetAllChannelsActive(ctx context.Context, req *vo.ChannelsActiveReq) ([]model.Channel, error)
	}
)

var (
	localChannelService IChannelService
)

func InitChannelService(channelService IChannelService) {
	localChannelService = channelService
}

func ChannelService() IChannelService {
	if localChannelService == nil {
		panic("ChannelService not initialized")
	}
	return localChannelService
}
