package database

import (
	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	if err := db.Migrator().DropTable(
		&model.CommunityRequest{},
		&model.PremiumRequest{},
		&model.UserReport{},
		); err != nil {
		return err
	}

	if err := db.AutoMigrate(
		&model.CommunityRequest{},
		&model.PremiumRequest{},
		&model.UserReport{},
		); err != nil {
		return err
	}

	return nil
}