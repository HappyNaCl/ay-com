package model

type UserCredential struct {
	Email   		string     `json:"email" gorm:"primaryKey"`
	Password		string 	   `json:"-"`
	QuestionID 		int        `json:"question_id" gorm:"not null"`
	Question    	*Question  `json:"question" gorm:"not null"`
	RefreshToken    *RefreshToken `json:"refreshToken" gorm:"foreignKey:Email;references:Email"`
	Answer			string     `json:"answer" gorm:"type:varchar(255);not null"`
	IsBanned 		bool       `json:"isBanned" gorm:"default:false"`
	IsDeactivated	bool       `json:"isDeactivated" gorm:"default:false"`
}