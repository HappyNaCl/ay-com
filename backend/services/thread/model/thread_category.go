package model

import (
	"time"

	"github.com/google/uuid"
)

type ThreadCategory struct {
	Id       	uuid.UUID 	`gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name    	string    	`gorm:"type:varchar(255);not null" json:"name"`
	CreatedAt 	time.Time   `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt 	time.Time   `gorm:"autoUpdateTime" json:"updatedAt"`
	Threads 	[]Thread 	`gorm:"many2many:thread_categories_threads;constraint:OnDelete:CASCADE;" json:"threads"`
	DeletedAt 	*time.Time 	`gorm:"autoDeleteTime" json:"deletedAt,omitempty"`
}