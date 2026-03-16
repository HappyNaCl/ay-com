package factory

import (
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/users/model"
)

type UserFactory struct {}

func NewUserFactory() *UserFactory {
	return &UserFactory{}
}

func (f *UserFactory) GetUser(req *users.CreateUserRequest) (*model.User, error) {
	return &model.User{
		Name: req.Name,
		Username: req.Username,
		Email: req.Email,
		AvatarURL: req.AvatarUrl,
		BannerURL: req.BannerUrl,
		DateOfBirth: time.Unix(req.DateOfBirth, 0),
		Gender: model.Gender(req.Gender),
	}, nil
}