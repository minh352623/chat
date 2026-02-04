package chatrooms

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
)

var ChatRooms = new(ChatRoomsController)

type ChatRoomsController struct {
}

// @Summary Create a new chat room
// @Description Create a new chat room with the given participants
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param chat_room body model.ChatRoom true "Chat room data"
// @Success 200 {object} model.ChatRoom
// @Router /chat-rooms [post]
func (c *ChatRoomsController) CreateChatRoom(ctx *gin.Context) {
	var chatRoom model.ChatRoom
	if err := ctx.ShouldBindJSON(&chatRoom); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	chatRoom.ID = uuid.New().String()
	chatRoom.CreatedAt = time.Now()
	chatRoom.UpdatedAt = time.Now()

	room, err := chat.ChatHandle().CreateChatRoom(ctx, chatRoom)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, room)

}

// @Summary Get a chat room by ID
// @Description Get a chat room by ID
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param id path string true "Chat room ID"
// @Success 200 {object} model.ChatRoom
// @Router /chat-rooms/{id} [get]
func (c *ChatRoomsController) GetChatRoomByID(ctx *gin.Context) {
	id := ctx.Param("id")
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	chatRoom, err := chatRoomRepo.GetChatRoomByID(ctx, id)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, chatRoom)
}

// @Summary Get a chat room by participants
// @Description Get a chat room by participants
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param query query vo.GetRoomsChatByUserReq true "query"
// @Success 200 {array} model.ChatRoom
// @Router /chat-rooms/participants [get]
// @Security bearerToken
func (c *ChatRoomsController) GetChatRoomByParticipants(ctx *gin.Context) {
	var data vo.GetRoomsChatByUserReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	chatRooms, err := chat.ChatInfo().GetRoomsChatByUser(ctx, data)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, chatRooms)
}

// @Summary Get detail participant chat by room chat
// @Description Get detail participant chat by room chat
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param id path string true "Chat room ID"
// @Success 200 {object} vo.GetDetailParticipantChatByRoomChatReq
// @Router /chat-rooms/detail-participant/{id} [get]
// @Param api_key query string true "Api key"
// @Security bearerToken
func (c *ChatRoomsController) GetDetailParticipantChatByRoomChat(ctx *gin.Context) {
	id := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	participants, err := chat.ChatInfo().GetDetailParticipantChatByRoomChat(ctx, id, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, participants)
}

// @Summary Get chat rooms by admin
// @Description Get chat rooms by admin
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param query query vo.GetRoomsChatByUserReq true "query"
// @Success 200 {array} model.ChatRoom
// @Router /chat-rooms/admin [get]
// @Security bearerToken
func (c *ChatRoomsController) GetChatRoomsByAdmin(ctx *gin.Context) {
	var data vo.GetRoomsChatByUserReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	chatRooms, err := chat.ChatInfo().GetRoomsChatByUserForAdmin(ctx, data, data.ApiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, chatRooms)
}

// @Summary Check last seen room
// @Description Check last seen room
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param query query vo.CheckLastSeenRoomReq true "query"
// @Success 200 {object} vo.CheckLastSeenRoomReq
// @Router /chat-rooms/check-last-seen-room [get]
// @Security bearerToken
func (c *ChatRoomsController) CheckLastSeenRoom(ctx *gin.Context) {
	var data vo.CheckLastSeenRoomReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	err = chat.ChatHandle().CheckLastSeenRoom(ctx, data)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "OK")
}

// @Summary Check last seen room admin
// @Description Check last seen room admin
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param query query vo.CheckLastSeenRoomReq true "query"
// @Success 200 {object} vo.CheckLastSeenRoomReq
// @Router /chat-rooms/check-last-seen-room-admin [get]
// @Security bearerToken
func (c *ChatRoomsController) CheckLastSeenRoomAdmin(ctx *gin.Context) {
	var data vo.CheckLastSeenRoomReq
	if err := ctx.ShouldBindQuery(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	data.UserID = userInfo.Sub.String()
	err = chat.ChatHandle().CheckLastSeenRoomAdmin(ctx, data, data.ApiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, "OK")
}

// @Summary Get or create a chat room
// @Description Get existing chat room or create a new one if not exists
// @Tags Admin - Chat Rooms
// @Accept json
// @Produce json
// @Param chat_room body vo.GetOrCreateChatRoomReq true "Chat room data"
// @Success 200 {object} model.ChatRoom
// @Router /chat-rooms/internal/get-or-create [post]
// @Security BasicAuth
func (c *ChatRoomsController) GetOrCreateChatRoom(ctx *gin.Context) {
	var data vo.GetOrCreateChatRoomReq
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}
	room, err := chat.ChatRoomUserService().GetOrCreateChatRoom(ctx, data)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, room)
}
