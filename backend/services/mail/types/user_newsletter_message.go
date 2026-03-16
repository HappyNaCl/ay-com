package types

type UserNewsletterMessage struct {
	Email   []string 	`json:"email"`
	Message string 		`json:"message"`
}