package factory

import (
	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"golang.org/x/crypto/bcrypt"
)

type CredentialFactory struct {}

func NewCredentialFactory() *CredentialFactory{
	return &CredentialFactory{}
}

func (cf *CredentialFactory) GetCredential(email, password, answer string, questionId int) (*model.UserCredential, error){
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err 
	}
	
	return &model.UserCredential{
		Email: email,
		Password: string(hash),
		Answer: answer,
		QuestionID: questionId,
	}, nil
}