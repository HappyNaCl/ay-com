package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error{
	db.Migrator().DropTable(&model.Question{})
	db.Migrator().DropTable(&model.UserCredential{})
	db.Migrator().DropTable(&model.RefreshToken{})

	err := db.AutoMigrate(&model.Question{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}
	
	err = db.AutoMigrate(&model.UserCredential{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	err = db.AutoMigrate(&model.RefreshToken{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	zap.L().Sugar().Infof("Migration successfull!")
	return nil
}