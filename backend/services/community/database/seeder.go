package database

import (
	"fmt"
	"math/rand"

	"github.com/HappyNaCl/tpa-web/backend/services/community/model"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	categoryNames := []string{
		"Gaming",
		"Technology",
		"Art",
		"Music",
		"Books",
		"Travel",
		"Fitness",
		"Education",
		"Movies",
		"Food",
	}

	var categories []model.CommunityCategory
	for _, name := range categoryNames {
		category := model.CommunityCategory{
			Id:   uuid.New(),
			Name: name,
		}
		categories = append(categories, category)
	}

	if err := db.Create(&categories).Error; err != nil {
		return fmt.Errorf("failed to seed community categories: %w", err)
	}


	const communityAmount = 100

	for i := 0; i < communityAmount; i++ {
		community := model.Community{}
		
		err := faker.FakeData(&community)
		if err != nil {
			return err
		}

		community.Id = uuid.New()
		community.LogoUrl = fmt.Sprintf("https://placehold.co/600x400?text=%s", community.Name)
		community.BannerUrl = fmt.Sprintf("https://placehold.co/1600x400?text=%s", community.Name)
		community.CategoryId =  categories[rand.Intn(len(categories))].Id

		err = db.Create(&community).Error
		if err != nil {
			panic(err)
		}
	}

	return nil
}