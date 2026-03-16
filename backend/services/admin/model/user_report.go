package model

import "github.com/google/uuid"

type UserReport struct {
	Id          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ReporterId  uuid.UUID `json:"reporterId" gorm:"type:uuid;not null"`
	UserId      uuid.UUID `json:"userId" gorm:"type:uuid;not null"`
	Reason      string    `json:"reason" gorm:"type:varchar(255);not null"`
	Status 		string    `json:"status" gorm:"type:varchar(20);not null"`
}