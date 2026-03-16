package model

type UserPreference struct {
	Email 				string `gorm:"primaryKey" json:"email"`
	LikeNotification	bool   `gorm:"default:true" json:"like_notification"`
	FollowNotification	bool   `gorm:"default:true" json:"follow_notification"`
	RepostNotification 	bool   `gorm:"default:true" json:"repost_notification"`
	MentionNotification bool   `gorm:"default:true" json:"mention_notification"`
	CommentNotification bool   `gorm:"default:true" json:"comment_notification"`
}