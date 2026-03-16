package model

import (
	"time"

	"github.com/google/uuid"
)

type Participant struct {
	ChatroomId  uuid.UUID	 `gorm:"type:uuid;primaryKey" json:"chatroomId"`
	Username    string 	 	 `gorm:"type:varchar(255);not null;primaryKey" json:"username"`
	CreatedAt   time.Time	 `gorm:"autoCreateTime" json:"createdAt"`
}