package model

type Repost struct {
	ThreadId 	string		`gorm:"primaryKey" json:"threadId"`
	UserId   	string 		`gorm:"primaryKey" json:"userId"`
	CreatedAt 	int64    	`gorm:"autoCreateTime" json:"createdAt"`
}