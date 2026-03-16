package model

import (
	"time"

	"github.com/google/uuid"
)

type PremiumRequest struct {
	Id 			 	   uuid.UUID 		`gorm:"type:uuid;primaryKey"`
	UserId       	   uuid.UUID 		`json:"userId" gorm:"type:uuid;not null"`
	Reason 		 	   string 			`json:"reason" gorm:"type:varchar(255);not null"`
	PhotoUrl 	 	   string 			`json:"photoUrl" gorm:"type:varchar(255);not null"`
	IdentityCardNumber string 			`json:"identityCardNumber" gorm:"type:varchar(255);not null"`
	Status 		 	   string 			`json:"status" gorm:"type:varchar(20);not null;default:'pending'"`	
	CreatedAt    	   time.Time     	`gorm:"autoCreateTime;not null" json:"createdAt"`	
}