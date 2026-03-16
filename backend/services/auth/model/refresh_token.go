package model

import "time"

type RefreshToken struct {
	Email 		 string 		`json:"email" gorm:"primaryKey"` 
	RefreshToken string			`json:"refreshToken"`
	ExpiresAt 	 time.Time		`json:"expiresAt"`
}