package initialize

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/application"
	"ecom/internal/service/application/types"
	"ecom/internal/service/channel"
	"ecom/internal/service/notification"
	"time"
)

func SendUserOnlineToChannel() error {
	// loop every 15 seconds
	for {
		time.Sleep(15 * time.Second)
		go getListUserOnlineForAdmin()
		go getListUserOnlineForUser()
	}
}

func getListUserOnlineForAdmin() error {
	go func() {
		_, err := notification.NotificationHandler().GetListUserOnline(context.TODO(), "online:index", false)
		if err != nil {
			return
		}
	}()

	_, applications, err := application.ApplicationInfo().GetApplicationInfo(context.TODO(), &types.GetAcademicYearWithPaginationParams{
		PaginationRequest: model.PaginationRequest{
			Page:  nil,
			Limit: nil,
		},
		Q: "",
	}, true)
	if err != nil {
		return err
	}

	for _, application := range applications {
		channels, err := channel.ChannelService().GetAllChannelsActive(context.TODO(), nil, application.ApiKey)
		if err != nil {
			return err
		}

		for _, channel := range channels {
			data, err := notification.NotificationHandler().GetListUserOnline(context.TODO(), "online:"+channel.ChannelSlug, false)
			if err != nil {
				return err
			}
			// send to channel online:manager
			notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
				"channel": "online:" + channel.ChannelSlug,
				"data":    data,
			})
		}
		time.Sleep(1 * time.Second)
	}

	return nil
}

func getListUserOnlineForUser() error {
	_, applications, err := application.ApplicationInfo().GetApplicationInfo(context.TODO(), &types.GetAcademicYearWithPaginationParams{
		PaginationRequest: model.PaginationRequest{
			Page:  nil,
			Limit: nil,
		},
		Q: "",
	}, true)
	if err != nil {
		return err
	}

	for _, application := range applications {
		channels, err := channel.ChannelService().GetAllChannelsActive(context.TODO(), nil, application.ApiKey)
		if err != nil {
			return err
		}
		data := make(map[string]bool)
		for _, channel := range channels {
			data[channel.ChannelSlug] = channel.IsOnline
		}
		// send to channel online:index
		notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
			"channel": "online:index",
			"data":    data,
		})
		time.Sleep(1 * time.Second)
	}
	return nil
}
