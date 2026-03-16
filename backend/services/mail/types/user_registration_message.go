package types

type UserRegistrationMessage struct {
	Email string `json:"email"`
	Username string `json:"username"`
}