package impl

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/utils/request"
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
