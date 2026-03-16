package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Gender string

const (
	Male   Gender = "male"
	Female Gender = "female"
)

type User struct {
	ID                     uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name                   string         `gorm:"type:varchar(255);not null" json:"name" faker:"name"`
	Username               string         `gorm:"type:varchar(255);unique;not null" json:"username" faker:"username"`
	Email                  string         `gorm:"type:varchar(255);unique;not null" json:"email" faker:"email"`
	Role 				   string         `gorm:"type:varchar(255);default:user;not null" json:"role" faker:"-"`
	Gender                 Gender         `gorm:"type:varchar(6);not null" json:"gender" faker:"-"`
	DateOfBirth            time.Time      `gorm:"type:date;not null" json:"dateOfBirth" faker:"-"`
	AvatarURL      		   string         `gorm:"type:text;not null" json:"avatarUrl" faker:"-"`
	BannerURL              string         `gorm:"type:text;not null" json:"bannerUrl" faker:"-"`
	Bio                    string         `gorm:"type:text" json:"bio"  faker:"sentence"`
	CreatedAt              time.Time      `gorm:"autoCreateTime" json:"createdAt" faker:"-"`
	UpdatedAt              time.Time      `gorm:"autoUpdateTime" json:"updatedAt" faker:"-"`
	IsPrivate              bool           `gorm:"default:false" json:"isPrivate"`
	IsPremium              bool           `gorm:"default:false" json:"isPremium"`
	IsVerified             bool           `gorm:"default:false" json:"isVerified"`
	SubscribedToNewsletter bool           `gorm:"default:false" json:"subscribedToNewsletter" faker:"-"`
	DeletedAt              gorm.DeletedAt `json:"-" faker:"-"`
	Followers			   []*User 		  `gorm:"many2many:user_follows;joinForeignKey:UserID;joinReferences:FollowerID" json:"followers,omitempty" faker:"-"`
	Following              []*User 		  `gorm:"many2many:user_follows;joinForeignKey:FollowerID;joinReferences:UserID" json:"following,omitempty" faker:"-"`
}
