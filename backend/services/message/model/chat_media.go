package model

import "github.com/google/uuid"

type ChatMedia struct {
	Id          uuid.UUID    		`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	ChatId      uuid.UUID    		`gorm:"type:uuid;not null" json:"chatId"`
	ChatMediaUrl string       		`gorm:"type:varchar(255);not null" json:"chatMediaUrl"`
	ChatMediaType string       		`gorm:"type:varchar(10);not null" json:"chatMediaType"`
}