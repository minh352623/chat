package messages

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

type MessagesController struct {
}

var Messages = new(MessagesController)

// @Summary Create a new message
// @Description Create a new message with the given room ID and content
// @Tags Messages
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
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	messageRepo := repo.NewMessageRepository(db)
	err := messageRepo.CreateMessage(&message)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, message)
}

// @Summary Get messages by room ID
// @Description Get messages by room ID
// @Tags Messages
// @Accept json
// @Produce json
// @Param room_id path string true "Room ID"
// @Success 200 {array} model.Message
// @Router /messages/room/{room_id} [get]
func (c *MessagesController) GetMessagesByRoomID(ctx *gin.Context) {
	roomID := ctx.Param("room_id")
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	messageRepo := repo.NewMessageRepository(db)
	messages, err := messageRepo.GetMessagesByRoomID(roomID)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.SuccessResponse(ctx, http.StatusOK, messages)
}
