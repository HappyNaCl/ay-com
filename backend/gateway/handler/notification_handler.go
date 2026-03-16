package handler

import (
	"net/http"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/notification"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type NotificationHandler struct {
	notificationService notification.NotificationServiceClient
	userService users.UserServiceClient
}


type NotificationRes struct {
	AuthorUsername string `json:"authorUsername"`
	AuthorName string `json:"authorName"`
	AuthorAvatar string `json:"authorAvatar"`
	AuthorId string `json:"authorId"`
	NotificationType string `json:"notificationType"`
	ThreadId string `json:"threadId"`
	NotificationId string `json:"notificationId"`
}

func NewNotificationHandler(nc, uc *grpc.ClientConn) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notification.NewNotificationServiceClient(nc),
		userService: users.NewUserServiceClient(uc),
	}
}

func (h *NotificationHandler) GetUserNotifications(c *gin.Context) {
	userId := c.Param("userId")
	if userId == "" {
		c.JSON(400, gin.H{"error": "userId is required"})
		return
	}

	res, err := h.notificationService.GetUserNotifications(c, &notification.GetUserNotificationsRequest{
		UserId: userId,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if len(res.Notifications) == 0 {
		c.JSON(200, gin.H{"data": []interface{}{}})
		return
	}

	actorIds := make([]string, 0, len(res.Notifications))
	actorsIdSet := make(map[string]bool)
	for _, notif := range res.Notifications {
		if !actorsIdSet[notif.ActorId] {
			actorsIdSet[notif.ActorId] = true
			actorIds = append(actorIds, notif.ActorId)
		}
	}

	miniProfiles, err := h.userService.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: actorIds,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = profile
	}

	notifications := make([]*NotificationRes, len(res.Notifications))
	for i, notif := range res.Notifications {
		res := &NotificationRes{
			NotificationType: notif.Type,
			ThreadId:        notif.ThreadId,
			AuthorId:        notif.ActorId,
			NotificationId: notif.Id,
		}

		if profile, exists := profileMap[notif.ActorId]; exists {
			res.AuthorName = profile.Name
			res.AuthorUsername = profile.Username
			res.AuthorAvatar = profile.AvatarUrl
		}

		notifications[i] = res
	}

	c.JSON(200, gin.H{"data": notifications})
}

func (h *NotificationHandler) GetNotificationPreference(c *gin.Context) {
	email := c.GetString("email")
	if email == "" {
		c.JSON(400, gin.H{"error": "email is required"})
		return
	}

	res, err := h.notificationService.GetNotificationPreference(c, &notification.GetNotificationPreferenceRequest{
		Email: email,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"data": res})
}

func (h *NotificationHandler) SetNotificationPreference(c *gin.Context) {
	email := c.GetString("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email is required"})
		return
	}
	
	var req struct {
		Email                 string `json:"-"`
		LikeNotification      bool   `json:"like_notification"`
		RepostNotification    bool   `json:"repost_notification"`
		FollowNotification    bool   `json:"follow_notification"`
		CommunityNotification bool   `json:"community_notification"`
		MentionsNotification  bool   `json:"mentions_notification"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var grpcReq notification.SetNotificationPreferenceRequest
	grpcReq.Email = email
	grpcReq.LikeNotification = req.LikeNotification
	grpcReq.RepostNotification = req.RepostNotification
	grpcReq.FollowNotification = req.FollowNotification
	grpcReq.CommunityNotification = req.CommunityNotification
	grpcReq.MentionsNotification = req.MentionsNotification

	_, err := h.notificationService.SetNotificationPreference(c, &grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "preferences updated successfully"})
}