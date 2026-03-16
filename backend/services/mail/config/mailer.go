package config

import (
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

func SetupDialer() (*gomail.Dialer, error) {
	server := os.Getenv("SMTP_SERVER")
	port := os.Getenv("SMTP_PORT")
	email := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	portInt, err := strconv.Atoi(port)

	if err != nil {
		return nil, err
	}

	dialer := gomail.NewDialer(server, portInt, email, password)
	
	return dialer, nil
}