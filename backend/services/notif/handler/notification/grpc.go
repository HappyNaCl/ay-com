package handler

import (
	"context"
	"errors"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/notification"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/service"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/types"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type NotificationGrpcHandler struct {
	service types.NotificationService

	notification.UnimplementedNotificationServiceServer
}

func NewNotificationGrpcHandler(conn *grpc.Server, db *gorm.DB, redis *redis.Client) {
	grpcHandler := &NotificationGrpcHandler{
		service: service.NewNotificationService(db, redis),
	}

	notification.RegisterNotificationServiceServer(conn, grpcHandler)
}

func (h *NotificationGrpcHandler) GetUserNotifications(ctx context.Context, req *notification.GetUserNotificationsRequest) (*notification.GetUserNotificationsResponse, error) {
	if req.UserId == "" {
		return nil, errors.New("no user id")
	}

	notifs, err := h.service.GetUserNotification(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	res := &notification.GetUserNotificationsResponse{
		Notifications: make([]*notification.Notification, len(notifs)),
	}

	for i, notif := range notifs {
		res.Notifications[i] = &notification.Notification{
			Id: notif.ID.String(),
			RecipientId: notif.RecipientId,
			ActorId: notif.ActorId,
			Type: string(notif.Type),
			ThreadId: *notif.ThreadId,
			CreatedAt: notif.CreatedAt.Unix(),
		}
	}

	return res, nil
}

func (h *NotificationGrpcHandler) GetNotificationPreference(ctx context.Context, req *notification.GetNotificationPreferenceRequest) (*notification.GetNotificationPreferenceResponse, error) {
	if req.Email == "" {
		return nil, errors.New("no email provided")
	}

	pref, err := h.service.GetNotificationPreference(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	res := &notification.GetNotificationPreferenceResponse{
		FollowNotification: pref.FollowNotification,
		MentionsNotification: pref.MentionNotification,
		RepostNotification: pref.RepostNotification,
		LikeNotification: pref.LikeNotification,
	}

	return res, nil
}

func (h *NotificationGrpcHandler) SetNotificationPreference(ctx context.Context, req *notification.SetNotificationPreferenceRequest) (*notification.SetNotificationPreferenceResponse, error) {
	if req.Email == "" {
		return nil, errors.New("no email provided")
	}

	err := h.service.SetNotificationPreference(ctx, req)
	if err != nil {
		return nil, err
	}

	return &notification.SetNotificationPreferenceResponse{
		Message: "success",
	}, nil
}