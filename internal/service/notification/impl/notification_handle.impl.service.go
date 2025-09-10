package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"errors"
	"fmt"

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
	return types.UsersOnlineRes{Users: users}, nil
}
