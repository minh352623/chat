package vo

import "ecom/internal/model"

type ChannelsReq struct {
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
	Search string `form:"search"`
}
type ChannelsActiveReq struct {
	UserID string `form:"user_id" binding:"omitempty" swaggerignore:"true"`
}
type Pagination struct {
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
	TotalItems int `json:"total_items"`
}
type ChannelsRes struct {
	Channels   []model.Channel `json:"channels"`
	Pagination Pagination      `json:"pagination"`
}

type SaveChannelsReq struct {
	Channels []SaveChannel `json:"channels"`
}
type SaveChannel struct {
	ChannelSlug string `json:"channel_slug"`
	Active      bool   `json:"active"`
}
