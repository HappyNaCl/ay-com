package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error{
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	db.Migrator().DropTable(&model.Like{})
	db.Migrator().DropTable(&model.Bookmark{})
	db.Migrator().DropTable(&model.Repost{})

	err := db.AutoMigrate(&model.Like{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	err = db.AutoMigrate(&model.Bookmark{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}
	
	err = db.AutoMigrate(&model.Repost{})
	if err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	zap.L().Sugar().Infof("Migration successfull!")
	return nil
}