package contacts

import (
	"ecom/internal/service/channel"
	"ecom/internal/service/notification"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var channel_online = "online:index"
var channel_online_admin = "online:manager"

type ContactsController struct {
}

var Contacts = new(ContactsController)

// @Summary Get all channel active
// @Description Get all channel active
// @Tags Contacts
// @Accept json
// @Produce json
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts [get]
// @Security bearerToken
func (c *ContactsController) GetAllChannelActive(ctx *gin.Context) {
	var req vo.ChannelsActiveReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	contacts, err := channel.ChannelService().GetAllChannelsActive(ctx, &req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, contacts)
}

// @Summary Get channel paginated
// @Description Get channel paginated
// @Tags Contacts
// @Accept json
// @Produce json
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts/paginated [get]
// @Param page query vo.ChannelsReq false "Page"
// @Security bearerToken
func (c *ContactsController) GetChannelPaginated(ctx *gin.Context) {
	var req vo.ChannelsReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	channels, err := channel.ChannelService().GetPaginatedChannels(ctx, &req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, channels)
}

// @Summary Save channels
// @Description Save channels
// @Tags Contacts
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
// @Tags Contacts
// @Accept json
// @Produce json
// @Success 200 {object} vo.ChannelsRes
// @Router /contacts/online [get]
// @Security bearerToken
func (c *ContactsController) GetListUserOnline(ctx *gin.Context) {
	data, err := notification.NotificationHandler().GetListUserOnline(ctx, channel_online_admin)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, data)
}
