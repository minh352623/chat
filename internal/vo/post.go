package vo

import "ecom/internal/model"

type ListPostReq struct {
	Page         int               `json:"page" form:"page" binding:"omitempty,min=1" default:"1"`
	Limit        int               `json:"limit" form:"limit" binding:"omitempty,min=1,max=100" default:"10"`
	Search       string            `json:"search" form:"search" binding:"omitempty"`
	Participants []string          `json:"participants" form:"participants" binding:"omitempty"`
	Types        []model.PostTypes `json:"types" form:"types" binding:"omitempty"`
}
