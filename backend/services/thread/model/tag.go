package model

import (
	"time"

	"github.com/google/uuid"
)


type Tag struct {
	Id          uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Tag 		string 	   `gorm:"type:varchar(255);not null;unique" json:"tag"`
	Threads 	[]Thread   `gorm:"many2many:thread_tags;" json:"threads,omitempty"`
	DeletedAt  *time.Time `gorm:"autoDeleteTime" json:"deletedAt,omitempty"`
}

type TopTags struct {
	Id     uuid.UUID 
	Tag    string
	Count  int
}