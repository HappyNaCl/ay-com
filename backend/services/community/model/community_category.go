package model

import "github.com/google/uuid"

type CommunityCategory struct {
	Id uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name string    `gorm:"type:varchar(100);not null;unique" json:"name"`
}