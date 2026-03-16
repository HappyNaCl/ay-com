package model

import (
	"time"

	"github.com/google/uuid"
)

type Chatroom struct {
	Id          	uuid.UUID    		`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name        	string       		`gorm:"type:varchar(255);nullable" json:"name"`
	Participants 	[]Participant 		`gorm:"foreignKey:ChatroomId" json:"participants"`
	Chats 	   		[]Chat       		`gorm:"foreignKey:ChatroomId" json:"chats"`
	CreatedAt   	time.Time			`gorm:"autoCreateTime" json:"createdAt"`
	IsPrivate     	bool				`gorm:"type:bool;default:false" json:"isPrivate"`
}