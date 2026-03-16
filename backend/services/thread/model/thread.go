package model

import (
	"time"

	"github.com/google/uuid"
)

type Audience string 

const (
	Everyone Audience = "everyone"
	Followers Audience = "followers"	
	Verified Audience = "verified"
)

type Thread struct {
	Id          uuid.UUID    		`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserId      uuid.UUID    		`gorm:"type:uuid;not null" json:"userId" faker:"-"`
	CommunityId *uuid.UUID    		`gorm:"type:uuid" json:"communityId" faker:"-"`
	ReplyingTo  *uuid.UUID 			`gorm:"type:uuid" json:"replyingTo" faker:"-"`
	Parent 		*Thread 			`gorm:"foreignKey:ReplyingTo;references:Id" json:"-" faker:"-"`
	Replies 	[]*Thread 			`gorm:"foreignKey:ReplyingTo;references:Id" json:"replies" faker:"-"`
	Content     string       		`gorm:"type:text;not null" json:"content" faker:"paragraph"`
	Audience  	Audience    		`gorm:"type:varchar(10);default:'everyone'" json:"audience" faker:"-"`
	CreatedAt   time.Time   		`gorm:"autoCreateTime" json:"createdAt" faker:"-"`
	UpdatedAt   time.Time    		`gorm:"autoUpdateTime" json:"updatedAt" faker:"-"`
	ScheduledAt *time.Time    		`gorm:"type:timestamp" json:"scheduledAt" faker:"-"`
	IsPinned    bool         		`gorm:"default:false" json:"isPinned" `
	Medias      []*ThreadMedia 		`gorm:"foreignKey:ThreadId" json:"medias" faker:"-"`
	Categories  []ThreadCategory	`gorm:"many2many:thread_categories_threads;constraint:OnDelete:CASCADE" json:"categories" faker:"-"`
	Tags        []*Tag             `gorm:"many2many:thread_tags;" json:"tags" faker:"-"`
}