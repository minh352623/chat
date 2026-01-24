package contacts

import (
	"ecom/internal/service/channel"
	"ecom/internal/service/notification"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ContactsController struct {
}

var Contacts = new(ContactsController)

// @Summary Get all channel active
// @Description Get all channel active
// @Tags Admin - Contacts
// @Accept json
// @Produce json
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts [get]
// @Security bearerToken
// @Param query query vo.ChannelsActiveReq true "query"
func (c *ContactsController) GetAllChannelActive(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var req vo.ChannelsActiveReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	contacts, err := channel.ChannelService().GetAllChannelsActive(ctx, &req, req.ApiKey, userInfo.Email)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, contacts)
}

// @Summary Save channels
// @Description Save channels
// @Tags Admin - Contacts
// @Accept json
// @Produce json
// @Param channels body vo.SaveChannelsReq true "Channels"
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts/save [post]
// @Security bearerToken
func (c *ContactsController) SaveChannels(ctx *gin.Context) {
	var channels vo.SaveChannelsReq
	if err := ctx.ShouldBindJSON(&channels); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	_, err := channel.ChannelService().SaveChannels(ctx, channels)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "Save channels success")
}

// @Summary Get list user online
// @Description Get list user online
// @Tags Admin - Contacts
// @Accept json
// @Produce json
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts/online [get]
// @Security bearerToken
func (c *ContactsController) GetListUserOnline(ctx *gin.Context) {
	data, err := notification.NotificationHandler().GetListUserOnline(ctx, consts.ChannelOnline, true)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, data)
}
