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

func (n *notificationHandlerImpl) SendNotification(sendNotificationDto types.NotificationData) error {
	url := fmt.Sprintf("%s/novu/send-notification", global.Config.Service.GatewayUrl)
	sendNovuNotificationDto := types.SendNovuNotificationDto{
		SendNotificationMessage: sendNotificationDto.Message,
		Type:                    sendNotificationDto.EventName,
	}

	dataReq := map[string]interface{}{
		"body":         sendNovuNotificationDto,
		"locale":       "en_VN",
		"subscriberId": sendNotificationDto.ChannelName,
		"title":        sendNotificationDto.Title,
	}

	// Prepare the request body
	reqBody, err := json.Marshal(dataReq)
	if err != nil {
		return err
	}

	// Fetch data from API
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Basic " + global.Config.Service.BasicAuthNotification,
	}

	_, body, requestErr := utils.Request("POST", url, reqBody, headers)

	// Define a structure to parse the response
	var response types.ApiResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return err
	}

	if requestErr != nil {
		return errors.New(response.Message)
	}

	var data *string
	if err := json.Unmarshal(response.Data, &data); err != nil {
		return fmt.Errorf("failed to parse response data: %w", err)
	}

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

func (n *notificationHandlerImpl) GetListUserOnline(ctx context.Context, channel string, isCache bool) (types.UsersOnlineRes, error) {
	cacheKey := fmt.Sprintf("users_online_%s", channel)
	// if isCache {
	// 	if cacheValue, err := redis.RedisService().Get(ctx, cacheKey); err == nil && cacheValue != "" {
	// 		data := types.UsersOnlineRes{}
	// 		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
	// 			global.Logger.Info("GetListUserOnline cache hit", zap.Any("data", data))
	// 			return data, nil
	// 		}
	// 	}
	// }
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
			global.Logger.Error("GetListUserOnline", zap.Error(err))
			return
		}
	}()
	return response, nil
}
