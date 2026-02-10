package routers

import (
	"ecom/internal/routers/activities"
	"ecom/internal/routers/application"
	"ecom/internal/routers/categories"
	chatroom "ecom/internal/routers/chat_room"
	"ecom/internal/routers/comment"
	"ecom/internal/routers/contacts"
	"ecom/internal/routers/crawler"
	groupchat "ecom/internal/routers/group_chat"
	"ecom/internal/routers/logs"
	"ecom/internal/routers/messages"
	"ecom/internal/routers/notification"
	"ecom/internal/routers/playlists"
	"ecom/internal/routers/post"
	"ecom/internal/routers/recommendation"
	"ecom/internal/routers/reels"
	"ecom/internal/routers/report"
	"ecom/internal/routers/search"
	"ecom/internal/routers/setting"
	"ecom/internal/routers/system"
	"ecom/internal/routers/users"
	"ecom/internal/routers/viewer_stats"
)

type RouterGroup struct {
	ChatRoomRouterGroup       chatroom.ChatRoomRouterGroup
	MessagesRouterGroup       messages.MessagesRouterGroup
	ContactsRouterGroup       contacts.ContactsRouterGroup
	LogsRouterGroup           logs.LogsRouterGroup
	PostRouterGroup           post.PostRouterGroup
	CommentRouterGroup        comment.CommentRouterGroup
	UserRouterGroup           users.UserRouterGroup
	ActivitiesRouterGroup     activities.ActivitiesRouterGroup
	NotificationRouterGroup   notification.NotificationRouterGroup
	SettingRouterGroup        setting.SettingRouterGroup
	ReelRouterGroup           reels.ReelRouterGroup
	PlaylistRouterGroup       playlists.PlaylistRouterGroup
	SearchRouterGroup         search.SearchRouterGroup
	RecommendationRouterGroup recommendation.RecommendationRouterGroup
	CrawlerRouterGroup        crawler.CrawlerRouterGroup
	ApplicationRouterGroup    application.ApplicationRouter
	CategoryRouterGroup       categories.CategoryRouterGroup
	GroupChatRouterGroup      groupchat.GroupChatRouterGroup
	SystemRouterGroup         system.SystemRouterGroup
	ReportRouterGroup         report.ReportRouter
	ViewerStatsRouterGroup    viewer_stats.ViewerStatsRouterGroup
}

var RouterGroupApp = new(RouterGroup)
