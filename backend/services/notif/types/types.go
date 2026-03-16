package types

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/notification"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/model"
)

type NotificationService interface {
	GetUserNotification(context context.Context, userId string) ([]*model.Notification, error)
	GetNotificationPreference(context context.Context, email string) (*model.UserPreference, error)
	SetNotificationPreference(context context.Context, pref *notification.SetNotificationPreferenceRequest) error
}

type ThreadNotification struct {
	ThreadId string 				`json:"threadId"`
	ActorId  string 				`json:"actorId"`
	Type     model.NotificationType `json:"type"`
}

type UserNotification struct {
	ActorId string `json:"userId"`
	RecipientId string `json:"recipientId"`
}

type UserNotificationMessage struct {
	Email string `json:"email"`
	Username string `json:"username"`
	Notification string `json:"notification"`
	SenderName string `json:"senderName"`
}