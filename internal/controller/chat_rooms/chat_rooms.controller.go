package chatrooms

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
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
// @Tags Chat Rooms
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

	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	err := chatRoomRepo.CreateChatRoom(&chatRoom)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, chatRoom)

}

// @Summary Get a chat room by ID
// @Description Get a chat room by ID
// @Tags Chat Rooms
// @Accept json
// @Produce json
// @Param id path string true "Chat room ID"
// @Success 200 {object} model.ChatRoom
// @Router /chat-rooms/{id} [get]
func (c *ChatRoomsController) GetChatRoomByID(ctx *gin.Context) {
	id := ctx.Param("id")
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	chatRoom, err := chatRoomRepo.GetChatRoomByID(id)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, chatRoom)
}

// @Summary Get a chat room by participants
// @Description Get a chat room by participants
// @Tags Chat Rooms
// @Accept json
// @Produce json
// @Param participants query []string true "Participants"
// @Success 200 {object} model.ChatRoom
// @Router /chat-rooms/participants [get]
func (c *ChatRoomsController) GetChatRoomByParticipants(ctx *gin.Context) {
	participants := ctx.QueryArray("participants")
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	chatRoomRepo := repo.NewChatRoomRepository(db)
	chatRoom, err := chatRoomRepo.GetChatRoomByParticipants(participants)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, chatRoom)
}
