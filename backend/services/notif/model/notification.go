package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	LikeNotification       NotificationType = "Like"
	FollowNotification     NotificationType = "Follow"
	RepostNotification     NotificationType = "Repost"
	MentionNotification    NotificationType = "Mention"
)

type Notification struct {
	ID         		 	 uuid.UUID  		`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	RecipientId    	 	 string  			`gorm:"type:uuid;not null" json:"recipientId"`
	Type 	 		 	 NotificationType   `gorm:"type:varchar(20);not null" json:"type"`
	ActorId              string 	  		`gorm:"type:uuid;not null" json:"actorId"`
	ThreadId 		   	*string  			`gorm:"type:uuid;not null" json:"threadId"`
	CreatedAt            time.Time          `gorm:"primaryKey;autoCreateTime" json:"createdAt"`
}