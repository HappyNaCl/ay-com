package model

import (
	"time"

	"github.com/google/uuid"
)


type CommunityRequest struct {
	Id              uuid.UUID          `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Name            string             `gorm:"not null" faker:"word"`
	LogoUrl         string             `gorm:"not null"`
	Description     string             `gorm:"not null" faker:"paragraph"`
	BannerUrl       string             `gorm:"not null"`
	Rules           string             `gorm:"not null" faker:"paragraph"`
	Status          string 		   	   `gorm:"not null;default:pending" json:"status"`
	CreatedAt       time.Time          `gorm:"autoCreateTime" json:"createdAt" faker:"-"`
	UpdatedAt       time.Time          `gorm:"autoUpdateTime" json:"updatedAt" faker:"-"`

	CategoryId      uuid.UUID          `gorm:"type:uuid;not null" json:"categoryId" faker:"-"`
}