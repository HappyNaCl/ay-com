package types

type UserVerificationMessage struct {
	Email string `json:"email"`
	OTP  string `json:"otp"`
}