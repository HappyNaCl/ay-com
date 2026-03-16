package model

import (
	"time"

	"github.com/google/uuid"
)

type Chat struct {
	Id          uuid.UUID    		`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	ChatroomId  uuid.UUID    		`gorm:"type:uuid;not null" json:"chatroomId"`
	Username 	string	    		`gorm:"type:varchar(255);not null" json:"username"`
	CreatedAt   time.Time       	`gorm:"autoCreateTime" json:"createdAt"`
	Content    	string       		`gorm:"type:text;nullable" json:"content"`
	Medias		[]ChatMedia 		`gorm:"foreignKey:ChatId" json:"chatMedia"`
}