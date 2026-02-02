package groupchat

import (
	groupchat "ecom/internal/controller/group_chat"
	"ecom/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type GroupChatRouter struct{}

func (r *GroupChatRouter) InitGroupChatRouter(Router *gin.RouterGroup) {
	// Public routes (with auth)
	groupChatPublic := Router.Group("groups")
	groupChatPublic.Use(middlewares.JWTAuth())
	{
		// Room management
		groupChatPublic.POST("", groupchat.GroupChat.CreateGroupRoom)
		groupChatPublic.GET("/my", groupchat.GroupChat.GetMyGroupRooms)
		groupChatPublic.GET("/:id", groupchat.GroupChat.GetGroupRoom)
		groupChatPublic.PUT("/:id/settings", groupchat.GroupChat.UpdateRoomSettings)
		groupChatPublic.POST("/:id/leave", groupchat.GroupChat.LeaveRoom)

		// Invite management
		groupChatPublic.POST("/:id/invite", groupchat.GroupChat.GenerateInviteLink)
		groupChatPublic.GET("/:id/invites", groupchat.GroupChat.GetRoomInvites)

		// Member management (owner only)
		groupChatPublic.GET("/:id/pending", groupchat.GroupChat.GetPendingMembers)
		groupChatPublic.POST("/:id/approve/:user_id", groupchat.GroupChat.ApproveMember)
		groupChatPublic.POST("/:id/reject/:user_id", groupchat.GroupChat.RejectMember)
		groupChatPublic.POST("/:id/kick/:user_id", groupchat.GroupChat.KickMember)
	}

	// Invite routes
	inviteRoutes := Router.Group("invites")
	inviteRoutes.Use(middlewares.JWTAuth())
	{
		inviteRoutes.DELETE("/:code", groupchat.GroupChat.DisableInvite)
	}

	// Join route
	joinRoute := Router.Group("join")
	joinRoute.Use(middlewares.JWTAuth())
	{
		joinRoute.POST("/:code", groupchat.GroupChat.JoinByInviteCode)
	}
}
