package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/channel"
	"ecom/internal/service/notification"
	"ecom/internal/service/redis"
	"ecom/internal/service/user"
	"ecom/internal/vo"
	"encoding/json"
	"sync"
	"time"

	"go.uber.org/zap"
)

type ChannelImplService struct {
	channelRepo repo.IChannelRepository
}

func NewChannelImplService(channelRepo repo.IChannelRepository) channel.IChannelService {
	return &ChannelImplService{channelRepo: channelRepo}
}

func (s *ChannelImplService) SaveChannels(ctx context.Context, channels vo.SaveChannelsReq) (string, error) {
	// check exits then update if not then create
	w := sync.WaitGroup{}
	for _, channel := range channels.Channels {
		w.Add(1)
		go func(channel *vo.SaveChannel) {
			defer w.Done()
			exists, err := s.channelRepo.GetChannelBySlug(ctx, channel.ChannelSlug)
			if err != nil {
				return
			}
			if exists != nil {
				s.channelRepo.ActiveChannel(ctx, channel.ChannelSlug, channel.Active)
			}
		}(&channel)
	}
	w.Wait()
	return "", nil
}

func (s *ChannelImplService) GetAllChannelsActive(ctx context.Context, req *vo.ChannelsActiveReq, key string, email string) (data []model.Channel, err error) {
	global.Logger.Info("GetAllChannelsActive", zap.Any("req", req))
	channels, err := s.getListChannel(ctx, key, email)
	if err != nil {
		return data, err
	}
	for i := 0; i < len(channels); i++ {
		channelSub := "online:" + channels[i].ChannelSlug
		users, err := notification.NotificationHandler().GetListUserOnline(ctx, channelSub, false)
		if err != nil {
			channels[i].IsOnline = false
			continue
		}
		channels[i].IsOnline = len(users.Users) > 0
	}
	return channels, nil
}

func (s *ChannelImplService) getListChannel(ctx context.Context, key string, email string) (data []model.Channel, err error) {
	cacheKey := "channels_active_" + key + "_" + email
	if cacheValue, err := redis.RedisService().Get(ctx, cacheKey); err == nil && cacheValue != "" {
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			return data, nil
		}
	}
	contacts, errRoles := user.UserService().GetAllRolesIsContact(ctx, key, email)
	if errRoles != nil {
		return data, errRoles
	}
	for _, contact := range *contacts {
		description := ""
		if contact.Description != nil && *contact.Description != "" {
			description = *contact.Description
		}
		channel := model.Channel{
			ID:          contact.ID.String(),
			ChannelSlug: contact.Slug,
			Name:        contact.Name,
			Active:      true,
			Logo:        contact.Logo,
			Description: description,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		data = append(data, channel)
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("GetAllChannelsActive", zap.Any("error", r))
			}
		}()
		cacheValue, err := json.Marshal(data)
		if err != nil {
			return
		}
		err = redis.RedisService().Set(ctx, cacheKey, cacheValue, time.Duration(60*5)*time.Second)
		if err != nil {
			return
		}
	}()
	return data, nil
}
