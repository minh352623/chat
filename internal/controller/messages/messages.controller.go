package messages

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/chat"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MessagesController struct {
}

var Messages = new(MessagesController)

// @Summary Create a new message
// @Description Create a new message with the given room ID and content
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param message body model.Message true "Message data"
// @Success 200 {object} model.Message
// @Router /messages [post]
func (c *MessagesController) CreateMessage(ctx *gin.Context) {
	var message model.Message
	if err := ctx.ShouldBindJSON(&message); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	message.ID = uuid.New().String()
	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()
	message.Timestamp = time.Now()
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	messageRepo := repo.NewMessageRepository(db)
	messageResult, err := messageRepo.CreateMessage(ctx, &message)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, messageResult)
}

// @Summary Get messages by room ID
// @Description Get messages by room ID
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param query query vo.GetMessagesByRoomChatReq true "query"
// @Param room_id path string true "Room ID"
// @Success 200 {object} vo.GetMessagesByRoomChatRes
// @Router /messages/room/{room_id} [get]
// @Security bearerToken
func (c *MessagesController) GetMessagesByRoomID(ctx *gin.Context) {
	var data vo.GetMessagesByRoomChatReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.RoomChatID = ctx.Param("room_id")
	data.UserID = userInfo.Sub.String()
	messages, err := chat.ChatInfo().GetMessagesByRoomChat(ctx, data)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, messages)
}

// @Summary Send message
// @Description Send message
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param body body vo.SendMessageReq true "body"
// @Success 200 {object} vo.SendMessageReq
// @Router /messages/send [post]
// @Security bearerToken
func (c *MessagesController) SendMessage(ctx *gin.Context) {
	var data vo.SendMessageReq
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.Logger.Error("SendMessage", zap.Any("error", r))
			}
		}()

		err = chat.ChatHandle().SendMessage(ctx, data)
		if err != nil {
			response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
			return
		}
	}()

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Đang gửi tin nhắn", "key": data.Key})

}

// @Summary Send message by admin
// @Description Send message by admin
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param body body vo.SendMessageByAdminReq true "body"
// @Success 200 {object} vo.SendMessageByAdminReq
// @Router /messages/send-by-admin [post]
// @Param api_key query string true "Api key"
// @Security bearerToken
func (c *MessagesController) SendMessageByAdmin(ctx *gin.Context) {
	var data vo.SendMessageByAdminReq
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err = chat.ChatHandle().SendMessageByAdmin(ctx, data, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "Đang gửi tin nhắn")
}

// @Summary Send message by admin
// @Description Send message by admin
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param body body vo.SendMessageByAdminAutoReq true "body"
// @Success 200 {object} vo.SendMessageByAdminReq
// @Router /messages/send-by-admin-auto [post]
// @Param api_key query string true "Api key"
// @Security BasicAuth
func (c *MessagesController) SendMessageByAdminAuto(ctx *gin.Context) {
	var data vo.SendMessageByAdminAutoReq
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err := chat.ChatHandle().SendMessageByAdminAuto(ctx, data, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "Đang gửi tin nhắn")
}

// @Summary Get total message new
// @Description Get total message new
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Success 200 {object} int
// @Router /messages/total-message-new [get]
// @Security bearerToken
func (c *MessagesController) GetTotalMessageNew(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	totalMessageNew, err := chat.ChatInfo().GetTotalMessageNew(ctx, vo.GetTotalMessageNewReq{UserID: userInfo.Sub.String()})
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, totalMessageNew)
}

// @Summary Get total message new for admin
// @Description Get total message new for admin
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Success 200 {object} int
// @Router /messages/total-message-new-admin [get]
// @Param api_key query string true "Api key"
// @Security bearerToken
func (c *MessagesController) GetTotalMessageNewForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	totalMessageNew, err := chat.ChatInfo().GetTotalMessageNewForAdmin(ctx, vo.GetTotalMessageNewReq{UserID: userInfo.Sub.String()}, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, totalMessageNew)
}

// @Summary Get new messages from point
// @Description Get new messages from point
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Success 200 {object} vo.GetMessagesByRoomChatRes
// @Param query query vo.GetNewMessagesFromPointReq true "query"
// @Router /messages/new-messages-from-point [get]
// @Security bearerToken
func (c *MessagesController) GetNewMessagesFromPoint(ctx *gin.Context) {
	var data vo.GetNewMessagesFromPointReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	messages, err := chat.ChatInfo().GetNewMessagesFromPoint(ctx, data)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, messages)
}

// @Summary Get message by id
// @Description Get message by id
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Success 200 {object} vo.GetMessageByIdReq
// @Param message_id path string true "Message ID"
// @Router /messages/{message_id}/detail [get]
// @Param api_key query string true "Api key"
// @Security bearerToken
func (c *MessagesController) GetMessageById(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	messageID := ctx.Param("message_id")
	message, err := chat.ChatInfo().GetMessageById(ctx, messageID, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, message)
}

// @Summary Unsend message
// @Description Unsend (recall) a message
// @Tags Admin - Messages
// @Accept json
// @Produce json
// @Param message_id path string true "Message ID"
// @Success 200 {object} map[string]string
// @Router /messages/{message_id}/unsend [post]
// @Param api_key query string false "Api key"
// @Security bearerToken
func (c *MessagesController) UnsendMessage(ctx *gin.Context) {
	messageID := ctx.Param("message_id")
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")

	err = chat.ChatHandle().UnsendMessage(ctx, messageID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Tin nhắn đã bị thu hồi"})
}
