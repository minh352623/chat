package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/redis"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"net/http"

	"go.uber.org/zap"
)

type notificationHandlerImpl struct {
}

func NewNotificationHandlerImpl() notification.INotificationHandler {
	return &notificationHandlerImpl{}
}

func (n *notificationHandlerImpl) SendNotification(channel string, message types.NotificationData) error {
	url := fmt.Sprintf("%s/novu/send-notification", global.Config.Service.GatewayUrl)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   message,
		Method: http.MethodPost,
	}, global.Config.Service.BasicAuthNotification)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}
	global.Logger.Info("Notification sent", zap.Any("data", data))
	return nil
}

func (n *notificationHandlerImpl) SendDataToSocket(message map[string]interface{}) error {
	url := fmt.Sprintf("%s/centrifugal/publish", global.Config.Service.GatewayUrl)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   message,
		Method: http.MethodPost,
	}, global.Config.Service.BasicAuthNotification)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}
	global.Logger.Info("SendDataToSocket sent", zap.Any("data", data))
	return nil
}

// DashboardSendNotification implements notification.INotificationHandler.
func (n *notificationHandlerImpl) DashboardSendNotification(dto model.DashboardNotificationDto) error {
	url := fmt.Sprintf("%s/internal/notifications/send", global.Config.Service.GatewayUrl)

	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   dto,
		Method: http.MethodPost,
	}, global.Config.Service.BasicAuthUser)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}

	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}

	global.Logger.Info("Notification sent", zap.Any("data", data))

	return nil
}

func (n *notificationHandlerImpl) GetListUserOnline(ctx context.Context, channel string) (types.UsersOnlineRes, error) {
	cacheKey := fmt.Sprintf("users_online_%s", channel)
	if cacheValue, err := redis.RedisService().Get(ctx, cacheKey); err == nil && cacheValue != "" {
		data := types.UsersOnlineRes{}
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			return data, nil
		}
	}
	url := fmt.Sprintf("%s/centrifugal/presence/%s", global.Config.Service.GatewayUrl, channel)
	res, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Method: http.MethodGet,
	}, global.Config.Service.BasicAuthNotification)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return types.UsersOnlineRes{}, err
	}
	data, err := request.FormatResponse(res, "data")
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return types.UsersOnlineRes{}, err
	}

	global.Logger.Info("SendDataToSocket sent", zap.Any("data", data))
	// convert to map[string]interface{}
	dataMap, err := utils.ConvertTo[map[string]map[string]interface{}](data)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return types.UsersOnlineRes{}, err
	}
	if dataMap["error"] != nil {
		return types.UsersOnlineRes{}, nil
	}
	if dataMap["result"] == nil || dataMap["result"]["presence"] == nil {
		return types.UsersOnlineRes{}, errors.New("result is nil")
	}
	presenceData, err := utils.ConvertTo[map[string]types.PresenceData](dataMap["result"]["presence"])
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return types.UsersOnlineRes{}, err
	}

	users := make([]string, 0)
	for _, presence := range presenceData {
		users = append(users, presence.User)
	}
	response := types.UsersOnlineRes{Users: users}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("GetListUserOnline", zap.Any("error", r))
			}
		}()
		cacheValue, err := json.Marshal(res)
		if err != nil {
			return
		}
		err = redis.RedisService().Set(ctx, cacheKey, string(cacheValue), time.Duration(60*5)*time.Second)
		if err != nil {
			return
		}
	}()
	return response, nil
}
