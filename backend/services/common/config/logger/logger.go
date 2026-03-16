package logger

import (
	"os"
	"sync"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

var once sync.Once

func init(){
	once.Do(func() {
		if err := godotenv.Load(); err != nil {	
			panic("Error loading .env file")
		}	

		appEnv := os.Getenv("APP_ENV")

		var logger *zap.Logger
		var err error

		if appEnv == "production" {
			logger, err = zap.NewProduction()
			if err != nil {
				panic("Error initializing logger")
			}
		} else {
			logger, err = zap.NewDevelopment()
			if err != nil {
				panic("Error initializing logger")
			}
		}

		zap.ReplaceGlobals(logger)
	})
}

func Sync() error {
	return zap.L().Sync()
}