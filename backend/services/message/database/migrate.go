package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	db.Migrator().DropTable(&model.ChatMedia{})
	db.Migrator().DropTable(&model.Participant{})
	db.Migrator().DropTable(&model.Chatroom{})
	db.Migrator().DropTable(&model.Chat{})
	db.Migrator().DropTable(&model.ChatHistory{})

	db.AutoMigrate(&model.ChatMedia{})
	db.AutoMigrate(&model.Participant{})
	db.AutoMigrate(&model.Chatroom{})
	db.AutoMigrate(&model.Chat{})
	db.AutoMigrate(&model.ChatHistory{})

	zap.L().Sugar().Infof("Migrations completed successfully")
	return nil
}