package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/cronjob"
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/service/notification/types"
	"ecom/internal/service/post"
	"ecom/internal/service/redis"
	"ecom/internal/utils"
	"ecom/internal/utils/request"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"net/http"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

type notificationHandlerImpl struct {
	cronService cronjob.ICronjobService
	db          *mongo.Database
}

func NewNotificationHandlerImpl(cronService cronjob.ICronjobService, db *mongo.Database) notification.INotificationHandler {
	service := &notificationHandlerImpl{
		cronService: cronService,
		db:          db,
	}
	if err := service.StartNotificationScheduler(); err != nil {
		global.Logger.Error("Failed to start notification scheduler", zap.Error(err))
	}
	return service
}

func (n *notificationHandlerImpl) StartNotificationScheduler() error {
	ctx := context.Background()

	n.cronService.AddInterval("notification_scheduler", 10*1000, func() {
		if err := n.processDueNotifications(ctx); err != nil {
			global.Logger.Error("Failed to process due notifications", zap.Error(err))
		}
	})

	return nil
}

func (n *notificationHandlerImpl) GetNotificationByPostID(ctx context.Context, postID bson.ObjectID) (model.Notification, error) {
	var notification model.Notification
	err := n.db.Collection("notifications").FindOne(ctx, bson.M{"post_id": postID}).Decode(&notification)
	if err != nil {
		return model.Notification{}, err
	}
	return notification, nil
}

func (n *notificationHandlerImpl) ProcessSendNotification(ctx context.Context, userNotifications []model.UserNotification, notiType string, title string, content string, postID bson.ObjectID) (int, error) {
	var notificationIds []bson.ObjectID
	for _, userNotification := range userNotifications {
		// err := notification.NotificationHandler().SendNotification(notificationTypes.NotificationData{
		// 	ChannelName: userNotification.UserID,
		// 	EventName:   notiType,
		// 	Title:       title,
		// 	Message: notificationTypes.SendNotificationMessage{
		// 		History:    nil,
		// 		Message: content,
		// 	},
		// })
		_, err := n.SendNotificationToUserDevices(&types.FcmSendNotificationToUserDevicesDto{
			SubscriberIDs: []uuid.UUID{uuid.MustParse(userNotification.UserID)},
			Title:         title,
			Body:          content,
		})
		if err == nil {
			n.db.Collection("user_notifications").InsertOne(ctx, userNotification)
			notificationIds = append(notificationIds, userNotification.NotificationID)
			fmt.Println("request send message success")
		}
	}

	// Sau khi gửi xong hết thì cập nhật trạng thái
	if len(notificationIds) > 0 {
		_, err := n.db.Collection("notifications").UpdateMany(ctx, bson.M{"_id": bson.M{"$in": notificationIds}}, bson.M{"$set": bson.M{"status": "sent"}})
		if err != nil {
			return http.StatusInternalServerError, fmt.Errorf("failed to update notifications status: %w", err)
		}

		_, err = n.db.Collection("posts").UpdateOne(ctx, bson.M{"_id": postID}, bson.M{"$set": bson.M{"notification_status": "sent"}})
		if err != nil {
			return http.StatusInternalServerError, fmt.Errorf("failed to update notification status: %w", err)
		}
	}

	return http.StatusOK, nil
}

func (n *notificationHandlerImpl) processDueNotifications(ctx context.Context) error {
	var unsendNotifications []model.Notification
	unsendNotiCurr, err := n.db.Collection("notifications").Find(ctx, bson.M{"status": "unsent", "scheduled_at": bson.M{"$lte": time.Now()}})

	if err == nil {
		if err = unsendNotiCurr.All(ctx, &unsendNotifications); err != nil {
			return err
		}

		if len(unsendNotifications) == 0 {
			//global.Logger.Info("No unsent notifications found")
			return nil
		}

		for _, item := range unsendNotifications {
			var postItem model.Post
			var userNotifications []model.UserNotification
			// Get post by id from unsent notification
			err := n.db.Collection("posts").FindOne(ctx, bson.M{"_id": item.PostID, "status": bson.M{"$in": []string{"published", "archived"}}}).Decode(&postItem)
			if err != nil {
				global.Logger.Error("Failed to get post from unsent notification", zap.Error(err))
				return fmt.Errorf("failed to get post from unsent notification: %w", err)
			}
			if len(postItem.Participants) > 0 {
				for _, participantID := range postItem.Participants {
					userNotifications = append(userNotifications, model.UserNotification{
						ID:             bson.NewObjectID(),
						NotificationID: item.ID,
						UserID:         participantID,
						Status:         model.NotificationStatusUnread,
						CreatedAt:      time.Now(),
						UpdatedAt:      time.Now(),
					})
				}
			}
			codeResult, err := n.ProcessSendNotification(ctx, userNotifications, item.Title, item.Title, item.Content, postItem.ID)
			if err != nil {
				global.Logger.Error(
					"Failed to send notification",
					zap.Int("code", codeResult),
					zap.Error(err),
					zap.String("notification_id", item.ID.String()),
				)
			}

			err = post.PostCacheService().InvalidatePostCache(ctx, postItem.ID.Hex())
			if err != nil {
				global.Logger.Error("Failed to invalidate post cache", zap.Error(err))
			}
			err = post.PostCacheService().InvalidatePostCache(ctx, post.PostCacheService().GeneratePostCacheKey(postItem.ID.Hex(), "with-comments"))
			if err != nil {
				global.Logger.Error("Failed to invalidate post cache", zap.Error(err))
			}
		}
	}

	return nil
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
	//global.Logger.Info("SendDataToSocket", zap.Any("data", message))
	//global.Logger.Info("SendDataToSocket", zap.Any("url", url))
	_, err := request.CallHttpWithInternal(request.RequestInternal{
		Url:    url,
		Data:   message,
		Method: http.MethodPost,
	}, global.Config.Service.BasicAuthNotification)
	if err != nil {
		global.Logger.Error("SendNotification", zap.Error(err))
		return err
	}
	//_, err := request.FormatResponse(res, "data")
	//if err != nil {
	//	global.Logger.Error("SendNotification", zap.Error(err))
	//	return err
	//}
	//global.Logger.Info("SendDataToSocket sent", zap.Any("data", data))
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
	if isCache {
		if cacheValue, err := redis.RedisService().Get(ctx, cacheKey); err == nil && cacheValue != "" {
			data := types.UsersOnlineRes{}
			if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
				global.Logger.Info("GetListUserOnline cache hit", zap.Any("data", data))
				return data, nil
			}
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

	//global.Logger.Info("SendDataToSocket sent", zap.Any("data", data))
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
		cacheValue, err := json.Marshal(response)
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

// SendNotificationToUserDevices implements notification.INotificationHandler.
func (n *notificationHandlerImpl) SendNotificationToUserDevices(dto *types.FcmSendNotificationToUserDevicesDto) (int, error) {
	url := fmt.Sprintf("%s/fcm/send-to-user-devices", global.Config.Service.GatewayUrl)

	reqBody, err := json.Marshal(dto)
	if err != nil {
		global.Logger.Error("failed to marshal request body", zap.Error(err))
		return http.StatusBadRequest, err
	}

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": fmt.Sprintf("Basic %s", global.Config.Service.BasicAuthNotification),
	}

	codeResult, _, err := utils.Request(http.MethodPost, url, reqBody, headers)
	if err != nil {
		global.Logger.Error("failed to send notification to user devices", zap.Error(err), zap.Int("codeResult", codeResult), zap.String("url", url), zap.Any("reqBody", reqBody))
		return codeResult, err
	}

	return codeResult, nil
}
