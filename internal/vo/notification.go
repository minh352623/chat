package vo

import "ecom/internal/model"

type ListNotificationReq struct {
	Page   int                        `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit  int                        `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
	Status []model.NotificationStatus `json:"status" form:"status" binding:"omitempty,min=1,max=100"`
}
