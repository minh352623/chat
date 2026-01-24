package notification

import (
	"ecom/internal/model"
	"ecom/internal/service/notification"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NotificationController struct{}

var Notification = new(NotificationController)

// GetUserNotifications godoc
// @Summary Get user notifications
// @Description Get paginated list of notifications for the authenticated user
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} model.NotificationListResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Security bearerToken
// @Router /notifications [get]
func (c *NotificationController) GetUserNotifications(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req vo.ListNotificationReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "invalid query parameters")
		return
	}

	notifications, err := notification.NotificationService().GetUserNotifications(ctx, userInfo.Sub.String(), req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get notifications")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, notifications)
}

// CountUserNotifications godoc
// @Summary Count notification with status
// @Description Count notification with status for the authenticated user
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Param status path model.NotificationStatus true "Count with notifications status"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /notifications/count-notifications/{status} [get]
// @Security bearerToken
func (c *NotificationController) CountNotifications(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	status := model.NotificationStatus(ctx.Param("status"))
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}
	totalNotifications, _ := notification.NotificationService().CountNotifications(ctx, userInfo.Sub.String(), status)
	response.SuccessResponse(ctx, http.StatusOK, totalNotifications)
}

// MarkNotificationAsRead godoc
// @Summary Mark notification as read
// @Description Mark a specific notification as read for the authenticated user
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Param request body model.MarkNotificationReadRequest true "Mark notification read request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /notifications/read [post]
// @Security bearerToken
func (c *NotificationController) MarkNotificationAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req model.MarkNotificationReadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if _, err := notification.NotificationService().MarkNotificationAsRead(ctx, userInfo.Sub.String(), req.NotificationID); err != nil {
		if err.Error() == "notification not found" {
			response.ErrorResponse(ctx, http.StatusNotFound, "notification not found")
			return
		}
		response.ErrorResponse(ctx, http.StatusInternalServerError, "failed to mark notification as read")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "notification marked as read"})
}

// MarkAllNotificationsAsRead godoc
// @Summary Mark all notifications as read
// @Description Mark all unread notifications as read for the authenticated user
// @Tags User - Notifications
// @Accept json
// @Produce json
// @Success 200 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /notifications/read-all [post]
// @Security bearerToken
func (c *NotificationController) MarkAllNotificationsAsRead(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := notification.NotificationService().MarkAllNotificationsAsRead(ctx, userInfo.Sub.String()); err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "failed to mark all notifications as read")
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "all notifications marked as read"})
}
