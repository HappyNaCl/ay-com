package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error{
	questions := []model.Question{
		{ID: 1, Question: "What was the name of your first pet?"},
		{ID: 2, Question: "What city were you born in?"},
		{ID: 3, Question: "What is your favorite video game?"},
		{ID: 4, Question: "What was the name of your first school?"},
		{ID: 5, Question: "What was your childhood nickname?"},
	}

	res := db.Create(&questions)

	if res.Error != nil {
		panic("Failed to seed questions: " + res.Error.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("Tungtung_00"), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Sugar().Errorf("Failed to hash password: %v", err)
		return err
	}
	
	hashedStr := string(hashedPassword)
	creds := []model.UserCredential{
		{Email: "yuyu@gmail.com", Password: hashedStr, QuestionID: 1, Answer: "yoyoyoyo"},
		{Email: "yoyo@gmail.com", Password: hashedStr, QuestionID: 1, Answer: "yoyoyoyo"},
		{Email: "titi@gmail.com", Password: hashedStr, QuestionID: 1, Answer: "yoyoyoyo"},
		{Email: "toto@gmail.com", Password: hashedStr, QuestionID: 1, Answer: "yoyoyoyo"},
		{Email: "yuyuforgor@gmail.com", Password: hashedStr, QuestionID: 1, Answer: "yoyoyoyo"},
	}

	err = db.Create(&creds).Error
	if err != nil {
		return err
	}


	zap.L().Sugar().Infof("Seed successfull!")
	return nil
}