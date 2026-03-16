package config

import (
	"os"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase(envKey string) (*gorm.DB, error){
	url := os.Getenv(envKey)
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	zap.L().Sugar().Infof("Database successfully connected!")
	return db, nil
}