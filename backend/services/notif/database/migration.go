package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/notif/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)


func Migrate(db *gorm.DB) error{
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	db.Migrator().DropTable(&model.Notification{})
	db.Migrator().DropTable(&model.UserPreference{})

	err := db.AutoMigrate(&model.Notification{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	err = db.AutoMigrate(&model.UserPreference{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	zap.L().Info("Database migrated successfully")
	return nil
}