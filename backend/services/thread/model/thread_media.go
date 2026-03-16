package model

import (
	"time"

	"github.com/google/uuid"
)

type MediaType string

const (
	Image MediaType = "image"
	Video MediaType = "video"
)

type ThreadMedia struct {
	Id        	uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	ThreadId  	uuid.UUID `gorm:"type:uuid;not null" json:"threadId"`
	MediaUrl 	string `gorm:"type:text;not null" json:"mediaUrl"`
	MediaType 	MediaType `gorm:"type:varchar(8);not null" json:"mediaType"`
	CreatedAt 	time.Time `gorm:"autoCreateTime" json:"createdAt"`
	DeletedAt 	*time.Time `gorm:"autoDeleteTime" json:"deletedAt,omitempty"`
}