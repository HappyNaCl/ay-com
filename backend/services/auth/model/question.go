package model

type Question struct {
	ID          int    `json:"id" gorm:"primaryKey"`
	Question    string `json:"question" gorm:"type:varchar(255);not null"`
}