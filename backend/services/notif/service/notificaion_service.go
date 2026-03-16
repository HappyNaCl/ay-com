package service

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/notification"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/model"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/types"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type NotificationService struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewNotificationService(db *gorm.DB, redis *redis.Client) types.NotificationService {
	return &NotificationService{
		db:    db,
		redis: redis,
	}
}

func (n *NotificationService) GetUserNotification(context context.Context, userId string) ([]*model.Notification, error) {
	var notifs []*model.Notification

	err := n.db.Where("recipient_id = ?", userId).Order("created_at DESC").Find(&notifs).Error

	if err != nil {
		return nil, err
	}

	return notifs, err
}

func (n *NotificationService) GetNotificationPreference(context context.Context, email string) (*model.UserPreference, error) {
	var pref model.UserPreference

	err := n.db.Where("email = ?", email).First(&pref).Error

	if err == gorm.ErrRecordNotFound {
		pref.Email = email
		pref.LikeNotification = true
		pref.FollowNotification = true
		pref.RepostNotification = true
		pref.MentionNotification = true
		pref.CommentNotification = true
		err = n.db.Create(&pref).Error	
		if err != nil {
			return nil, err
		}
	}

	if err != nil {
		return nil, err
	}

	return &pref, nil
}

func (n *NotificationService) SetNotificationPreference(context context.Context, pref *notification.SetNotificationPreferenceRequest) error {
	var userPref model.UserPreference
	err := n.db.Where("email = ?", pref.Email).First(&userPref).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			userPref = model.UserPreference{
				Email: pref.Email,
			}
		} else {
			return err
		}
	}
	userPref.LikeNotification = pref.LikeNotification
	userPref.FollowNotification = pref.FollowNotification
	userPref.RepostNotification = pref.RepostNotification
	userPref.MentionNotification = pref.MentionsNotification

	if err := n.db.Save(&userPref).Error; err != nil {
		return err
	}
	return nil
}