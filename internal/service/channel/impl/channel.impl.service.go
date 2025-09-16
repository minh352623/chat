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
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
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

func (s *ChannelImplService) GetPaginatedChannels(ctx context.Context, req *vo.ChannelsReq) (*vo.ChannelsRes, error) {
	// get channel first
	// default page 1 and limit 10
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 10
	}

	channelFirst, errChannel := s.channelRepo.GetChanelFirst(ctx)
	if errChannel != nil && errChannel != mongo.ErrNoDocuments {
		return nil, errChannel
	}
	fmt.Println("channelFirst", channelFirst)
	if channelFirst == nil || channelFirst.ID == "" {
		// get all contacts and save to db
		contacts, errRoles := user.UserService().GetAllRolesIsContact(ctx)
		if errRoles != nil {
			return nil, errRoles
		}
		channelsInit := []model.Channel{}
		for _, contact := range *contacts {
			channel := model.Channel{
				ID:          uuid.New().String(),
				ChannelSlug: contact.Slug,
				Name:        contact.Name,
				Active:      false,
				Logo:        contact.Logo,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}
			channelsInit = append(channelsInit, channel)
		}
		global.Logger.Info("channelsInit", zap.Any("channelsInit", channelsInit))
		if len(channelsInit) > 0 {
			_, err := s.channelRepo.SaveChannels(ctx, &channelsInit)
			if err != nil {
				return nil, err
			}
		}
	}

	//
	var (
		channels   *[]model.Channel
		totalItems int64
		err        error
	)
	channelsChan := make(chan *[]model.Channel, 1)
	totalItemsChan := make(chan int64, 1)
	errChan := make(chan error, 2)
	go func() {
		channels, err = s.channelRepo.GetPaginatedChannels(ctx, req.Page, req.Limit, req.Search)
		if err != nil {
			errChan <- err
		} else {
			channelsChan <- channels
		}
	}()
	go func() {
		totalItems, err = s.channelRepo.CountChannels(ctx)
		if err != nil {
			errChan <- err
		} else {
			totalItemsChan <- totalItems
		}
	}()
	for i := 0; i < 2; i++ {
		select {
		case err := <-errChan:
			return nil, err
		case channels = <-channelsChan:
		case totalItems = <-totalItemsChan:
		}
	}
	return &vo.ChannelsRes{
		Channels: *channels,
		Pagination: vo.Pagination{
			Page:       req.Page,
			TotalPages: int(math.Ceil(float64(totalItems) / float64(req.Limit))),
			TotalItems: int(totalItems),
		},
	}, nil
}

func (s *ChannelImplService) GetAllChannelsActive(ctx context.Context, req *vo.ChannelsActiveReq) (data []model.Channel, err error) {
	channels, err := s.getListChannel(ctx)
	if err != nil {
		return data, err
	}
	for i := 0; i < len(channels); i++ {
		channelSub := "online:" + channels[i].ChannelSlug
		users, err := notification.NotificationHandler().GetListUserOnline(ctx, channelSub, false)
		if err != nil {
			return data, err
		}
		channels[i].IsOnline = len(users.Users) > 0
	}
	return channels, nil
}

func (s *ChannelImplService) getListChannel(ctx context.Context) (data []model.Channel, err error) {
	cacheKey := "channels_active"
	if cacheValue, err := redis.RedisService().Get(ctx, cacheKey); err == nil && cacheValue != "" {
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			return data, nil
		}
	}
	contacts, errRoles := user.UserService().GetAllRolesIsContact(ctx)
	if errRoles != nil {
		return data, errRoles
	}
	for _, contact := range *contacts {
		channel := model.Channel{
			ID:          contact.ID.String(),
			ChannelSlug: contact.Slug,
			Name:        contact.Name,
			Active:      true,
			Logo:        contact.Logo,
			Description: *contact.Description,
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
