package model

import "github.com/google/uuid"


type ChatHistory struct {
	Username	string		   	`gorm:"type:varchar(255);primaryKey;" json:"username"`
	ChatroomId 	uuid.UUID   	`gorm:"type:uuid;primaryKey;" json:"chatroomId"`
	IsShown 	bool			`gorm:"type:bool;default:true" json:"isShown"`
}