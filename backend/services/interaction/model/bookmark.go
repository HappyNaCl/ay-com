package model

type Bookmark struct {
	ThreadId 	string `gorm:"primaryKey" json:"thread_id"`
	UserId   	string `gorm:"primaryKey" json:"user_id"`
	CreatedAt 	int64 `gorm:"autoCreateTime" json:"created_at"`
}