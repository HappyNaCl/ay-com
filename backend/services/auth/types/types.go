package types

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
)

type AuthService interface {
	Register(ctx context.Context, req *auth.RegisterRequest) (bool, error)
	Login(ctx context.Context, email, password string) (string, string, error)
	Refresh(ctx context.Context, refreshToken string) (string, string, error)
	IsEmailExist(ctx context.Context, email string) (bool, error)
	VerifyAnswer(ctx context.Context, email, answer string) (bool, error)
	ChangePassword(ctx context.Context, email, password, answer string) error
	Logout(ctx context.Context, id string) error
	UpdatePassword(ctx context.Context, email, currentPassword, newPassword string) error 
	DeactivateAccount(ctx context.Context, email string) error

	BanUser(ctx context.Context, email string) error
	UnbanUser(ctx context.Context, email string) error
	GetAllCredential(ctx context.Context) ([]*model.UserCredential, error)
}

type QuestionService interface {
	GetQuestion(ctx context.Context, req *auth.QuestionRequest) ([]*auth.Question, error)
	GetQuestionByEmail(ctx context.Context, email string) (*model.Question, error)
}

type OTPService interface {
	CreateOTP(ctx context.Context, email string) error
	VerifyOTP(ctx context.Context, otp, email string) (bool, error)
}

type UserVerificationMessage struct {
	Email string `json:"email"`
	OTP  string `json:"otp"`
}

type UserRegistrationMessage struct {
	Email string `json:"email"`
	Username string `json:"username"`
}