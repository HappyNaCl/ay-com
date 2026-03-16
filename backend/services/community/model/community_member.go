package model

import "github.com/google/uuid"

type CommunityMember struct {
	CommunityId uuid.UUID `gorm:"type:uuid;not null;primaryKey" json:"communityId"`
	UserId      uuid.UUID `gorm:"type:uuid;not null;primaryKey" json:"userId"`
	Role        string    `gorm:"not null;default:member" json:"role"`

	Community   Community `gorm:"foreignKey:CommunityId;constraint:OnDelete:CASCADE;" json:"-"`
}