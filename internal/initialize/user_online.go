package initialize

import (
	"context"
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
	channels, err := channel.ChannelService().GetAllChannelsActive(context.TODO(), nil)
	if err != nil {
		return err
	}
	go func() {
		_, err := notification.NotificationHandler().GetListUserOnline(context.TODO(), "online:index", false)
		if err != nil {
			return
		}
	}()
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

	return nil
}

func getListUserOnlineForUser() error {
	channels, err := channel.ChannelService().GetAllChannelsActive(context.TODO(), nil)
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
	return nil
}
