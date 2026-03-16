package main

import (
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/mail/rabbitmq"
	"github.com/joho/godotenv"
)

func main(){
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	logger.Sync()

	err = rabbitmq.SetupConsumer()
	if err != nil {
		panic(err)
	}
	
}