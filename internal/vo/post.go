package vo

import "ecom/internal/model"

type ListPostReq struct {
	Page         int                `json:"page" form:"page" binding:"omitempty,min=1" default:"1"`
	Limit        int                `json:"limit" form:"limit" binding:"omitempty,min=1,max=100" default:"10"`
	Search       string             `json:"search" form:"search" binding:"omitempty"`
	Participants []string           `json:"participants" form:"participants" binding:"omitempty"`
	Types        []model.PostTypes  `json:"types" form:"types" binding:"omitempty"`
	Status       []model.PostStatus `json:"status" form:"status" binding:"omitempty"`
	FromDate     string             `json:"from_date" form:"from_date" binding:"omitempty"`
	ToDate       string             `json:"to_date" form:"to_date" binding:"omitempty"`
	IsAll        bool               `json:"is_all" form:"is_all" binding:"omitempty" default:"true"`
	ApiKey       string             `json:"api_key" form:"api_key" binding:"required"`
}
