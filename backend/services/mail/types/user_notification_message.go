package types

type UserNotificationMessage struct {
	Email string `json:"email"`
	Username string `json:"username"`
	Notification string `json:"notification"`
	SenderName string `json:"senderName"`
}