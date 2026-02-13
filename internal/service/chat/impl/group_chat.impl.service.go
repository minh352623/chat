package impl

import (
	"bytes"
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/application"
	"ecom/internal/service/chat"
	"ecom/internal/service/notification"
	"ecom/internal/service/r2"
	"ecom/internal/vo"
	consts "ecom/pkg/const"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type groupChatServiceImpl struct {
	roomRepo        repo.IChatRoomRepository
	roomUserRepo    repo.IChatRoomUserRepository
	inviteRepo      repo.IChatRoomInviteRepository
	applicationInfo application.IApplicationInfo
	baseInviteURL   string
}

func NewGroupChatServiceImpl(
	roomRepo repo.IChatRoomRepository,
	roomUserRepo repo.IChatRoomUserRepository,
	inviteRepo repo.IChatRoomInviteRepository,
	applicationInfo application.IApplicationInfo,
	baseInviteURL string,
) chat.IGroupChatService {
	return &groupChatServiceImpl{
		roomRepo:        roomRepo,
		roomUserRepo:    roomUserRepo,
		inviteRepo:      inviteRepo,
		applicationInfo: applicationInfo,
		baseInviteURL:   baseInviteURL,
	}
}

// Room management

func (s *groupChatServiceImpl) CreateGroupRoom(ctx context.Context, req vo.CreateGroupRoomReq) (*model.ChatRoom, error) {
	logoURL := req.Logo

	// Check if logo is base64 and upload to R2
	if req.Logo != "" && strings.HasPrefix(req.Logo, "data:") {
		// Generate a unique key for the logo
		logoKey := fmt.Sprintf("group-logo-%s", uuid.New().String())

		imageDtos := []model.ImageDto{
			{
				Key:    logoKey,
				Base64: req.Logo,
			},
		}

		tag := fmt.Sprintf("chat-rooms/%s", uuid.New().String())
		_, uploadResponses, err := r2.R2Service().UploadFileBase64(ctx, tag, imageDtos)
		if err != nil {
			global.Logger.Error("Failed to upload group logo to R2", zap.Error(err))
			return nil, fmt.Errorf("failed to upload logo: %w", err)
		}

		if len(uploadResponses) > 0 {
			logoURL = uploadResponses[0].Url
		}
	}

	room := &model.ChatRoom{
		ID:                uuid.New().String(),
		Name:              req.Name,
		Logo:              logoURL,
		ApiKey:            req.ApiKey,
		OwnerID:           req.OwnerID,
		RoomType:          model.RoomTypeGroup,
		JoinMode:          req.JoinMode,
		MessagePermission: req.MessagePermission,
		Participants:      []string{req.OwnerID},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	createdRoom, err := s.roomRepo.CreateGroupRoom(room)
	if err != nil {
		global.Logger.Error("Failed to create group room", zap.Error(err))
		return nil, fmt.Errorf("failed to create group room in repository: %w", err)
	}

	// Create owner as member with Owner role
	err = s.roomUserRepo.CreateChatRoomUserWithRole(
		createdRoom.ID,
		req.OwnerID,
		req.ApiKey,
		model.RoleOwner,
		model.StatusActive,
	)
	if err != nil {
		global.Logger.Error("Failed to create owner membership", zap.Error(err))
		return nil, fmt.Errorf("failed to create owner membership: %w", err)
	}

	return createdRoom, nil
}

func (s *groupChatServiceImpl) GetGroupRoom(ctx context.Context, roomID string, userID string, apiKey string) (*vo.GetGroupRoomRes, error) {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.RoomType != model.RoomTypeGroup {
		return nil, errors.New("room is not a group room")
	}

	if room.ApiKey != apiKey {
		return nil, errors.New("invalid api key")
	}

	// Security Check: If room is not public, user must be a member to see details
	status, _ := s.roomUserRepo.GetMemberStatus(roomID, userID, apiKey)
	if room.JoinMode != model.JoinModeAuto && (status != model.StatusActive && status != model.StatusPending) && room.OwnerID != userID {
		return nil, errors.New("you do not have permission to view this group")
	}

	// Get pending count for owner
	var pendingCount int
	if room.OwnerID == userID {
		pending, _ := s.roomUserRepo.GetPendingMembers(roomID, apiKey)
		pendingCount = len(pending)
	}

	// TODO: Populate members list if needed, currently skipping for performance
	// but keeping the structure as defined in VO

	return &vo.GetGroupRoomRes{
		Room:         room,
		PendingCount: pendingCount,
		IsOwner:      room.OwnerID == userID,
		UserRole: func() int {
			if room.OwnerID == userID {
				return model.RoleOwner
			}
			if status == model.StatusActive {
				return model.RoleMember
			}
			return -1
		}(),
	}, nil
}

func (s *groupChatServiceImpl) UpdateRoomSettings(ctx context.Context, roomID string, userID string, req vo.UpdateRoomSettingsReq, apiKey string) error {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	if room.OwnerID != userID {
		return errors.New("only room owner can update settings")
	}

	logoURL := req.Logo
	// Check if logo is base64 and upload to R2
	if req.Logo != "" && strings.HasPrefix(req.Logo, "data:") {
		logoKey := fmt.Sprintf("group-logo-%s", uuid.New().String())
		imageDtos := []model.ImageDto{
			{
				Key:    logoKey,
				Base64: req.Logo,
			},
		}

		tag := fmt.Sprintf("chat-rooms/%s", uuid.New().String())
		_, uploadResponses, err := r2.R2Service().UploadFileBase64(ctx, tag, imageDtos)
		if err != nil {
			global.Logger.Error("Failed to upload group logo to R2 during update", zap.Error(err))
			return fmt.Errorf("failed to upload logo: %w", err)
		}

		if len(uploadResponses) > 0 {
			logoURL = uploadResponses[0].Url
		}
	}

	if err := s.roomRepo.UpdateRoomSettings(roomID, req.Name, logoURL, req.JoinMode, req.MessagePermission); err != nil {
		return fmt.Errorf("failed to update room settings in repository: %w", err)
	}

	return nil
}

func (s *groupChatServiceImpl) GetMyGroupRooms(ctx context.Context, userID string, apiKey string) ([]*model.ChatRoom, error) {
	// Should return all rooms where user is an active member (Owner, Admin, or Member)
	return s.roomRepo.GetRoomsByParticipant(userID, apiKey)
}

func (s *groupChatServiceImpl) SearchGroupRooms(ctx context.Context, query string, userID string, apiKey string) ([]*model.ChatRoom, error) {
	if query == "" {
		return []*model.ChatRoom{}, nil
	}
	// Return both public and private groups as requested
	return s.roomRepo.SearchGroupRooms(query, apiKey)
}

// Invite management

func (s *groupChatServiceImpl) GenerateInviteLink(ctx context.Context, roomID string, userID string, maxUses int, expiresInDays int, apiKey string) (*model.ChatRoomInvite, string, error) {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return nil, "", errors.New("invalid api key")
	}

	// Only owner or admin can generate invite links
	role, err := s.roomUserRepo.GetMemberRole(roomID, userID, apiKey)
	if err != nil {
		return nil, "", fmt.Errorf("failed to check member role: %w", err)
	}
	if role != model.RoleOwner && role != model.RoleAdmin {
		return nil, "", errors.New("only owner or admin can generate invite links")
	}

	var expiresAt *time.Time
	if expiresInDays > 0 {
		t := time.Now().AddDate(0, 0, expiresInDays)
		expiresAt = &t
	}

	invite := &model.ChatRoomInvite{
		RoomID:    roomID,
		CreatedBy: userID,
		MaxUses:   maxUses,
		ExpiresAt: expiresAt,
	}

	createdInvite, err := s.inviteRepo.Create(invite)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create invite record: %w", err)
	}

	// Generate invite link using external service
	inviteLink, err := s.createShortLink(ctx, room, createdInvite, apiKey)
	if err != nil {
		global.Logger.Error("Failed to create short link", zap.Error(err))
		return nil, "", fmt.Errorf("failed to create short link: %w", err)
	}

	// Update room with invite link
	if err := s.roomRepo.UpdateInviteLink(roomID, inviteLink); err != nil {
		global.Logger.Error("Failed to update room invite link", zap.Error(err))
		// Log error but don't fail the request as the link was generated successfully
	}

	return createdInvite, inviteLink, nil
}

func (s *groupChatServiceImpl) createShortLink(ctx context.Context, room *model.ChatRoom, invite *model.ChatRoomInvite, apiKey string) (string, error) {
	// 1. Prepare data for base64
	inviteData := vo.RoomInviteData{
		Type:       "room-invite",
		RoomID:     room.ID,
		InviteCode: invite.InviteCode,
		Name:       room.Name,
		Logo:       room.Logo,
	}

	jsonData, err := json.Marshal(inviteData)
	if err != nil {
		return "", err
	}

	base64Data := base64.StdEncoding.EncodeToString(jsonData)

	// Get TargetUrl from Application config
	targetURL := "yaah://callback"
	_, app, err := s.applicationInfo.GetApplicationByKey(ctx, apiKey)
	if err == nil && app != nil && app.TargetUrl != "" {
		targetURL = app.TargetUrl
	}

	target := fmt.Sprintf("%s?data=%s", targetURL, base64Data)

	// 2. Prepare request for Short Link API
	reqBody := vo.CreateShortLinkReq{
		Target:        target,
		Domain:        global.Config.ShortLink.Domain,
		Description:   fmt.Sprintf("Invite to join %s", room.Name),
		OgTitle:       room.Name,
		OgSiteName:    "Yaah Chat",
		OgDescription: fmt.Sprintf("Join %s on Yaah Chat", room.Name),
		OgImg:         room.Logo,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	// 3. Send request
	url := fmt.Sprintf("%s/api/v2/links", global.Config.ShortLink.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", global.Config.ShortLink.ApiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("external service returned status: %d", resp.StatusCode)
	}

	var res vo.CreateShortLinkRes
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	return res.Link, nil
}

func (s *groupChatServiceImpl) GetInvitesByRoom(ctx context.Context, roomID string, userID string, apiKey string) ([]*model.ChatRoomInvite, error) {
	// Validate API Key by fetching room
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return nil, errors.New("invalid api key")
	}

	// Check if user is owner or admin
	role, err := s.roomUserRepo.GetMemberRole(roomID, userID, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check member role: %w", err)
	}
	if role != model.RoleOwner && role != model.RoleAdmin {
		return nil, errors.New("only owner or admin can view invite links")
	}

	invites, err := s.inviteRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invites from repository: %w", err)
	}

	return invites, nil
}

func (s *groupChatServiceImpl) DisableInvite(ctx context.Context, inviteCode string, userID string, apiKey string) error {
	invite, err := s.inviteRepo.GetByCode(inviteCode)
	if err != nil {
		return fmt.Errorf("failed to fetch invite by code: %w", err)
	}

	room, err := s.roomRepo.GetChatRoomByID(ctx, invite.RoomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	// Check if user is owner or admin of the room
	role, err := s.roomUserRepo.GetMemberRole(invite.RoomID, userID, apiKey)
	if err != nil {
		return fmt.Errorf("failed to check member role: %w", err)
	}
	if role != model.RoleOwner && role != model.RoleAdmin {
		return errors.New("only owner or admin can disable invite links")
	}

	if err := s.inviteRepo.Disable(inviteCode); err != nil {
		return fmt.Errorf("failed to disable invite in repository: %w", err)
	}

	return nil
}

// Join flow

func (s *groupChatServiceImpl) JoinByInviteCode(ctx context.Context, inviteCode string, userID string, apiKey string) (*model.ChatRoom, string, error) {
	invite, err := s.inviteRepo.GetByCode(inviteCode)
	if err != nil {
		return nil, "", fmt.Errorf("invalid or expired invite code: %w", err)
	}

	// 1. Check if invite is disabled
	if invite.Status == model.InviteStatusDisabled {
		return nil, "", errors.New("this invite link has been disabled")
	}

	// 2. Check maximum usage
	if invite.MaxUses > 0 && invite.UsedCount >= invite.MaxUses {
		return nil, "", errors.New("this invite link has reached its maximum usage limit")
	}

	// 3. Check expiration
	if invite.ExpiresAt != nil && time.Now().After(*invite.ExpiresAt) {
		return nil, "", errors.New("this invite link has expired")
	}

	room, err := s.roomRepo.GetChatRoomByID(ctx, invite.RoomID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return nil, "", errors.New("invalid api key")
	}

	if room.Status == model.RoomStatusArchived {
		return nil, "", errors.New("cannot join an archived room")
	}

	// Check if user is already a member
	statusActive := model.StatusActive
	existingMember, _ := s.roomUserRepo.GetChatRoomUserByRoomIDAndUserID(invite.RoomID, userID, apiKey, &statusActive)
	if existingMember != nil {
		if existingMember.Status == model.StatusActive {
			return room, "already_joined", nil
		}
		if existingMember.Status == model.StatusPending {
			return room, "pending", nil
		}
		// If kicked or left, allow rejoin
	}

	// Increment invite usage
	if err := s.inviteRepo.IncrementUsedCount(inviteCode); err != nil {
		global.Logger.Error("Failed to increment invite usage", zap.Error(err))
	}

	// Determine join status based on room settings
	var status int
	var statusStr string

	if room.JoinMode == model.JoinModeAuto {
		status = model.StatusActive
		statusStr = "joined"
		// Add to participants
		if err := s.roomRepo.AddParticipant(room.ID, userID); err != nil {
			global.Logger.Error("Failed to add participant", zap.Error(err))
		}
	} else {
		status = model.StatusPending
		statusStr = "pending"
	}

	// Create or update member record
	if existingMember != nil {
		err = s.roomUserRepo.UpdateMemberStatus(invite.RoomID, userID, status, apiKey)
	} else {
		err = s.roomUserRepo.CreateChatRoomUserWithRole(
			invite.RoomID,
			userID,
			apiKey,
			model.RoleMember,
			status,
		)
	}

	if err != nil {
		return nil, "", fmt.Errorf("failed to update/create membership: %w", err)
	}

	if status == model.StatusActive {
		go s.notifyChatEvent(context.WithoutCancel(ctx), room.ID, userID, "member_joined", fmt.Sprintf("User %s has joined the group", userID), room.Participants)
	}

	return room, statusStr, nil
}

func (s *groupChatServiceImpl) JoinGroup(ctx context.Context, roomID string, userID string, apiKey string) (*model.ChatRoom, string, error) {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return nil, "", errors.New("invalid api key")
	}

	if room.Status == model.RoomStatusArchived {
		return nil, "", errors.New("cannot join an archived room")
	}

	// Check if room allows direct joining (public room) OR requires approval
	// If it's Private (via invite only), JoinMode might be different, but here we check JoinMode directly
	// If JoinMode is Auto, anyone can join. If Approval, anyone can request.

	// Check if user is already a member
	statusActive := model.StatusActive
	existingMember, _ := s.roomUserRepo.GetChatRoomUserByRoomIDAndUserID(roomID, userID, apiKey, &statusActive)
	if existingMember != nil {
		if existingMember.Status == model.StatusActive {
			return room, "already_joined", nil
		}
		if existingMember.Status == model.StatusPending {
			return room, "pending", nil
		}
		// If kicked or left, allow rejoin
	}

	// Determine join status based on room settings
	var status int
	var statusStr string
	if room.JoinMode == model.JoinModeAuto {
		status = model.StatusActive
		statusStr = "joined"
		// Add to participants
		if err := s.roomRepo.AddParticipant(room.ID, userID); err != nil {
			global.Logger.Error("Failed to add participant", zap.Error(err))
		}
		room.Participants = append(room.Participants, userID)
	} else {
		status = model.StatusPending
		statusStr = "pending"
	}

	// Create or update member record
	if existingMember != nil {
		err = s.roomUserRepo.UpdateMemberStatus(roomID, userID, status, apiKey)
	} else {
		err = s.roomUserRepo.CreateChatRoomUserWithRole(
			roomID,
			userID,
			apiKey,
			model.RoleMember,
			status,
		)
	}

	if err != nil {
		return nil, "", fmt.Errorf("failed to update/create membership: %w", err)
	}

	if status == model.StatusActive {
		go s.notifyChatEvent(context.WithoutCancel(ctx), room.ID, userID, "member_joined", fmt.Sprintf("User %s has joined the group", userID), room.Participants)
	}

	return room, statusStr, nil
}

// Member management

func (s *groupChatServiceImpl) GetPendingMembers(ctx context.Context, roomID string, userID string, apiKey string) ([]*model.ChatRoomUser, error) {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return nil, errors.New("invalid api key")
	}

	if room.OwnerID != userID {
		return nil, errors.New("only room owner can view pending members")
	}

	members, err := s.roomUserRepo.GetPendingMembers(roomID, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending members from repository: %w", err)
	}

	return members, nil
}

func (s *groupChatServiceImpl) ApproveMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	if room.OwnerID != ownerID {
		return errors.New("only room owner can approve members")
	}

	// Check member status
	status, err := s.roomUserRepo.GetMemberStatus(roomID, memberID, apiKey)
	if err != nil {
		return fmt.Errorf("failed to get member status: %w", err)
	}
	if status != model.StatusPending {
		return errors.New("member is not pending approval")
	}

	// Update status to Active
	if err := s.roomUserRepo.UpdateMemberStatus(roomID, memberID, model.StatusActive, apiKey); err != nil {
		return fmt.Errorf("failed to update member status to active: %w", err)
	}

	// Add to participants
	if err := s.roomRepo.AddParticipant(roomID, memberID); err != nil {
		return fmt.Errorf("failed to add participant to group: %w", err)
	}

	go s.notifyChatEvent(context.WithoutCancel(ctx), roomID, memberID, "member_approved", fmt.Sprintf("User %s join request has been approved", memberID), append(room.Participants, memberID))

	return nil
}

func (s *groupChatServiceImpl) RejectMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	if room.OwnerID != ownerID {
		return errors.New("only room owner can reject members")
	}

	// Delete the pending member record
	if err := s.roomUserRepo.DeleteMember(roomID, memberID, apiKey); err != nil {
		return fmt.Errorf("failed to delete member record: %w", err)
	}

	go s.notifyChatEvent(context.WithoutCancel(ctx), roomID, memberID, "member_rejected", "Your requested join to the group was rejected", []string{memberID})

	return nil
}

func (s *groupChatServiceImpl) KickMember(ctx context.Context, roomID string, ownerID string, memberID string, apiKey string) error {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	if room.OwnerID != ownerID {
		return errors.New("only room owner can kick members")
	}

	if memberID == ownerID {
		return errors.New("owner cannot kick themselves")
	}

	// Update status to Kicked
	if err := s.roomUserRepo.RemoveMember(roomID, memberID, apiKey); err != nil {
		return fmt.Errorf("failed to update member status to kicked: %w", err)
	}

	// Remove from participants
	if err := s.roomRepo.RemoveParticipant(roomID, memberID); err != nil {
		return fmt.Errorf("failed to remove participant from group: %w", err)
	}

	go s.notifyChatEvent(context.WithoutCancel(ctx), roomID, memberID, "member_kicked", fmt.Sprintf("User %s was kicked from the group", memberID), room.Participants)

	return nil
}

func (s *groupChatServiceImpl) LeaveRoom(ctx context.Context, roomID string, userID string, apiKey string) error {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	// 1. Get all active members to check counts and roles
	activeStatus := model.StatusActive
	members, err := s.roomUserRepo.GetMembersByRoomID(roomID, apiKey, &activeStatus)
	if err != nil {
		return fmt.Errorf("failed to fetch active members: %w", err)
	}

	// 2. Check if user is actually in the room
	var currentUser *model.ChatRoomUser
	for _, m := range members {
		if m.UserID == userID {
			currentUser = m
			break
		}
	}
	if currentUser == nil {
		return errors.New("user is not an active member of this room")
	}

	// 3. Logic for Owner
	if currentUser.Role == model.RoleOwner {
		// Case: Last person in group (must be the owner)
		if len(members) == 1 {
			// Archive the room
			if err := s.roomRepo.UpdateRoomStatus(roomID, model.RoomStatusArchived); err != nil {
				return fmt.Errorf("failed to archive room: %w", err)
			}
		} else {
			// Case: More than 1 person, check if there's another owner
			hasOtherOwner := false
			for _, m := range members {
				if m.UserID != userID && m.Role == model.RoleOwner {
					hasOtherOwner = true
					break
				}
			}

			if !hasOtherOwner {
				return errors.New("owner cannot leave the room as the last owner, transfer ownership first or delete the room")
			}
		}
	}

	// 4. Standard Leave Logic: Update status to Left
	if err := s.roomUserRepo.UpdateMemberStatus(roomID, userID, model.StatusLeft, apiKey); err != nil {
		return fmt.Errorf("failed to update member status to left: %w", err)
	}

	// 5. Remove from participants
	if err := s.roomRepo.RemoveParticipant(roomID, userID); err != nil {
		return fmt.Errorf("failed to remove participant from group: %w", err)
	}

	go s.notifyChatEvent(context.WithoutCancel(ctx), roomID, userID, "member_left", fmt.Sprintf("User %s left the group", userID), room.Participants)

	return nil
}

// Permission check

func (s *groupChatServiceImpl) CanUserSendMessage(ctx context.Context, roomID string, userID string, apiKey string) (bool, error) {
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return false, fmt.Errorf("failed to fetch room: %w", err)
	}
	if room.ApiKey != apiKey {
		return false, errors.New("invalid api key")
	}

	// Check if user is active member
	status, err := s.roomUserRepo.GetMemberStatus(roomID, userID, apiKey)
	if err != nil || status != model.StatusActive {
		return false, errors.New("user is not an active member of this room")
	}

	// Check message permission
	if room.MessagePermission == model.MessagePermissionOwnerOnly {
		return room.OwnerID == userID, nil
	}

	return true, nil
}

func (s *groupChatServiceImpl) AssignOwner(ctx context.Context, roomID string, currentOwnerID string, newOwnerID string, apiKey string) error {
	// 1. Fetch room
	room, err := s.roomRepo.GetChatRoomByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to fetch room: %w", err)
	}

	if room.ApiKey != apiKey {
		return errors.New("invalid api key")
	}

	// 2. Security Check: Only current owner can assign new owner
	if room.OwnerID != currentOwnerID {
		return errors.New("only the current owner can assign a new owner")
	}

	if currentOwnerID == newOwnerID {
		return errors.New("you are already the owner of this room")
	}

	// 3. Check if new owner is an active member of the room
	status, err := s.roomUserRepo.GetMemberStatus(roomID, newOwnerID, apiKey)
	if err != nil {
		return fmt.Errorf("failed to check new owner membership: %w", err)
	}
	if status != model.StatusActive {
		return errors.New("new owner must be an active member of the room")
	}

	// 4. Update room owner in chat_rooms collection
	if err := s.roomRepo.UpdateOwner(ctx, roomID, newOwnerID); err != nil {
		return fmt.Errorf("failed to update room owner: %w", err)
	}

	// 5. Update roles in chat_room_users collection
	// Demote current owner to Member
	if err := s.roomUserRepo.UpdateMemberRole(roomID, currentOwnerID, model.RoleMember, apiKey); err != nil {
		// Log error but continue as the primary owner was updated
		global.Logger.Error("Failed to demote current owner role", zap.String("roomID", roomID), zap.String("userID", currentOwnerID), zap.Error(err))
	}

	// Promote new owner to Owner role
	if err := s.roomUserRepo.UpdateMemberRole(roomID, newOwnerID, model.RoleOwner, apiKey); err != nil {
		return fmt.Errorf("failed to promote new owner role: %w", err)
	}

	go s.notifyChatEvent(context.WithoutCancel(ctx), roomID, newOwnerID, "ownership_transferred", fmt.Sprintf("User %s is now the new owner", newOwnerID), room.Participants)

	return nil
}
func (s *groupChatServiceImpl) notifyChatEvent(ctx context.Context, roomID string, userID string, action string, message string, participants []string) {
	defer func() {
		if r := recover(); r != nil {
			global.Logger.Error("notifyChatEvent panic", zap.String("roomID", roomID), zap.Any("error", r))
		}
	}()

	for _, p := range participants {
		_ = notification.NotificationHandler().SendDataToSocket(map[string]interface{}{
			"channel": "user:" + p,
			"data": map[string]interface{}{
				"transaction_type": consts.TransactionTypeChat,
				"action":           action,
				"room_id":          roomID,
				"detail": map[string]interface{}{
					"user_id": userID,
					"room_id": roomID,
				},
				"message": message,
				"success": true,
			},
			"timestamp": time.Now().Unix(),
		})
	}
}
