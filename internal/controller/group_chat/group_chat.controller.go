package groupchat

import (
	_ "ecom/internal/model"
	"ecom/internal/service/chat"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var GroupChat = new(GroupChatController)

type GroupChatController struct{}

// @Summary Create a new group chat room
// @Description Create a new group chat room with the current user as owner
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param body body vo.CreateGroupRoomReq true "Create group room request"
// @Param api_key query string true "Api key"
// @Success 201 {object} vo.CreateGroupRoomRes
// @Router /chat/groups [post]
// @Security bearerToken
func (c *GroupChatController) CreateGroupRoom(ctx *gin.Context) {
	var req vo.CreateGroupRoomReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}
	req.ApiKey = apiKey

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	req.OwnerID = userInfo.Sub.String()

	room, err := chat.GroupChatService().CreateGroupRoom(ctx, req)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create group: "+err.Error())
		return
	}

	// Generate initial invite link
	invite, inviteLink, err := chat.GroupChatService().GenerateInviteLink(ctx, room.ID, req.OwnerID, 0, 0, req.ApiKey)
	if err != nil {
		// Room created but failed to generate invite - still return success with empty invite
		response.SuccessResponse(ctx, http.StatusCreated, vo.CreateGroupRoomRes{
			Room:       room,
			InviteLink: "",
			InviteCode: "",
		})
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, vo.CreateGroupRoomRes{
		Room:       room,
		InviteLink: inviteLink,
		InviteCode: invite.InviteCode,
	})
}

// @Summary Search group rooms
// @Description Search for group chat rooms by name (returns both public and private)
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param api_key query string true "Api key"
// @Success 200 {array} model.ChatRoom
// @Router /chat/groups/search [get]
// @Security bearerToken
func (c *GroupChatController) SearchGroupRooms(ctx *gin.Context) {
	query := ctx.Query("q")
	apiKey := ctx.Query("api_key")

	if query == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Search query is required")
		return
	}
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	rooms, err := chat.GroupChatService().SearchGroupRooms(ctx, query, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Search failed: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, rooms)
}

// @Summary Get group room details
// @Description Get detailed information about a group chat room
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} vo.GetGroupRoomRes
// @Router /chat/groups/{id} [get]
// @Security bearerToken
func (c *GroupChatController) GetGroupRoom(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	userID := userInfo.Sub.String()

	res, err := chat.GroupChatService().GetGroupRoom(ctx, roomID, userID, apiKey)
	if err != nil {
		// Map domain errors to HTTP status
		if strings.Contains(err.Error(), "not found") {
			response.ErrorResponse(ctx, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "permission") || strings.Contains(err.Error(), "not have permission") {
			response.ErrorResponse(ctx, http.StatusForbidden, err.Error())
		} else {
			response.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// @Summary Update group room settings
// @Description Update join mode and message permission settings
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Param body body vo.UpdateRoomSettingsReq true "Settings to update"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/settings [put]
// @Security bearerToken
func (c *GroupChatController) UpdateRoomSettings(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	var req vo.UpdateRoomSettingsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().UpdateRoomSettings(ctx, roomID, userInfo.Sub.String(), req.JoinMode, req.MessagePermission, apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to update settings: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Settings updated"})
}

// @Summary Generate invite link
// @Description Generate a new invite link for the group room
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Param body body vo.GenerateInviteLinkReq true "Invite options"
// @Success 201 {object} vo.GenerateInviteLinkRes
// @Router /chat/groups/{id}/invite [post]
// @Security bearerToken
func (c *GroupChatController) GenerateInviteLink(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	var req vo.GenerateInviteLinkReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	invite, inviteLink, err := chat.GroupChatService().GenerateInviteLink(ctx, roomID, userInfo.Sub.String(), req.MaxUses, req.ExpiresInDays, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to generate invite link: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, vo.GenerateInviteLinkRes{
		InviteCode: invite.InviteCode,
		InviteLink: inviteLink,
		Invite:     invite,
	})
}

// @Summary Get room invite links
// @Description Get all invite links for the group room
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Success 200 {array} model.ChatRoomInvite
// @Router /chat/groups/{id}/invites [get]
// @Security bearerToken
func (c *GroupChatController) GetRoomInvites(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	invites, err := chat.GroupChatService().GetInvitesByRoom(ctx, roomID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to get invites: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, invites)
}

// @Summary Disable invite link
// @Description Disable an invite link
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param code path string true "Invite code"
// @Param api_key query string true "Api key"
// @Success 200 {object} map[string]string
// @Router /chat/groups/invites/{code} [delete]
// @Security bearerToken
func (c *GroupChatController) DisableInvite(ctx *gin.Context) {
	code := ctx.Param("code")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().DisableInvite(ctx, code, userInfo.Sub.String(), apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to disable invite: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Invite disabled"})
}

// @Summary Join group by invite code
// @Description Join a group chat room using an invite code
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param code path string true "Invite code"
// @Param api_key query string false "API key"
// @Success 200 {object} vo.JoinByInviteCodeRes
// @Router /chat/groups/join/{code} [post]
// @Security bearerToken
func (c *GroupChatController) JoinByInviteCode(ctx *gin.Context) {
	code := ctx.Param("code")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	room, status, err := chat.GroupChatService().JoinByInviteCode(ctx, code, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Failed to join: "+err.Error())
		return
	}

	var message string
	switch status {
	case "joined":
		message = "Đã tham gia nhóm thành công"
	case "pending":
		message = "Yêu cầu tham gia đã được gửi, đang chờ phê duyệt"
	case "already_joined":
		message = "Bạn đã là thành viên của nhóm này"
	}

	response.SuccessResponse(ctx, http.StatusOK, vo.JoinByInviteCodeRes{
		Room:    room,
		Status:  status,
		Message: message,
	})
}

// @Summary Join group
// @Description Join a group chat room directly (for public rooms or requiring approval)
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} vo.JoinByInviteCodeRes
// @Router /chat/groups/{id}/join [post]
// @Security bearerToken
func (c *GroupChatController) JoinGroup(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	room, status, err := chat.GroupChatService().JoinGroup(ctx, roomID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Failed to join: "+err.Error())
		return
	}

	var message string
	switch status {
	case "joined":
		message = "Đã tham gia nhóm thành công"
	case "pending":
		message = "Yêu cầu tham gia đã được gửi, đang chờ phê duyệt"
	case "already_joined":
		message = "Bạn đã là thành viên của nhóm này"
	}

	response.SuccessResponse(ctx, http.StatusOK, vo.JoinByInviteCodeRes{
		Room:    room,
		Status:  status,
		Message: message,
	})
}

// @Summary Get pending members
// @Description Get list of members waiting for approval
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Success 200 {array} model.ChatRoomUser
// @Router /chat/groups/{id}/pending [get]
// @Security bearerToken
func (c *GroupChatController) GetPendingMembers(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	members, err := chat.GroupChatService().GetPendingMembers(ctx, roomID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to get pending members: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, members)
}

// @Summary Approve member
// @Description Approve a pending member to join the group
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param user_id path string true "User ID to approve"
// @Param api_key query string true "Api key"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/approve/{user_id} [post]
// @Security bearerToken
func (c *GroupChatController) ApproveMember(ctx *gin.Context) {
	roomID := ctx.Param("id")
	memberID := ctx.Param("user_id")
	apiKey := ctx.Query("api_key")

	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().ApproveMember(ctx, roomID, userInfo.Sub.String(), memberID, apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to approve member: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Member approved"})
}

// @Summary Reject member
// @Description Reject a pending member request
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param user_id path string true "User ID to reject"
// @Param api_key query string true "Api key"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/reject/{user_id} [post]
// @Security bearerToken
func (c *GroupChatController) RejectMember(ctx *gin.Context) {
	roomID := ctx.Param("id")
	memberID := ctx.Param("user_id")
	apiKey := ctx.Query("api_key")

	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().RejectMember(ctx, roomID, userInfo.Sub.String(), memberID, apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to reject member: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Member rejected"})
}

// @Summary Kick member
// @Description Remove a member from the group
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param user_id path string true "User ID to kick"
// @Param api_key query string true "Api key"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/kick/{user_id} [post]
// @Security bearerToken
func (c *GroupChatController) KickMember(ctx *gin.Context) {
	roomID := ctx.Param("id")
	memberID := ctx.Param("user_id")
	apiKey := ctx.Query("api_key")

	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().KickMember(ctx, roomID, userInfo.Sub.String(), memberID, apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to kick member: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Member kicked"})
}

// @Summary Leave group
// @Description Leave a group chat room
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/leave [post]
// @Security bearerToken
func (c *GroupChatController) LeaveRoom(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")

	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().LeaveRoom(ctx, roomID, userInfo.Sub.String(), apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to leave room: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Left the group"})
}

// @Summary Get my group rooms
// @Description Get all group rooms owned by the current user
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param api_key query string false "API key"
// @Success 200 {array} model.ChatRoom
// @Router /chat/groups/my [get]
// @Security bearerToken
func (c *GroupChatController) GetMyGroupRooms(ctx *gin.Context) {
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	rooms, err := chat.GroupChatService().GetMyGroupRooms(ctx, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get rooms: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, rooms)
}

// @Summary Assign new owner
// @Description Transfer group ownership to another active member
// @Tags Group Chat
// @Accept json
// @Produce json
// @Param id path string true "Room ID"
// @Param api_key query string true "Api key"
// @Param body body vo.AssignOwnerReq true "New owner info"
// @Success 200 {object} map[string]string
// @Router /chat/groups/{id}/assign-owner [put]
// @Security bearerToken
func (c *GroupChatController) AssignOwner(ctx *gin.Context) {
	roomID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Api key is required")
		return
	}

	var req vo.AssignOwnerReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}

	if err := chat.GroupChatService().AssignOwner(ctx, roomID, userInfo.Sub.String(), req.NewOwnerID, apiKey); err != nil {
		response.ErrorResponse(ctx, http.StatusForbidden, "Failed to assign owner: "+err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]string{"message": "Ownership transferred successfully"})
}
