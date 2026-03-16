package database

import (
	"fmt"
	"math/rand"

	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {

	categories := []model.ThreadCategory{
		{Name: "Trending"},
		{Name: "Technology"},
		{Name: "Anime"},
		{Name: "Sports"},
		{Name: "Memes"},
		{Name: "Health"},
		{Name: "Music"},
		{Name: "Gaming"},
	}
	

	db.Create(&categories)

	zap.L().Info("Seeded thread categories")
	uuids := []string{
		"0a7f63a7-90f7-4b94-91d1-6e6170c0838a",
		"2e5d5c5c-4b60-4c3d-ae13-7d1e3c4c5581",
		"b3a9d161-570b-4c1a-b0f6-ff4d2cbeb64d",
		"cd3ed3c5-3a1c-4c7f-90ba-e173d7347f13",
		"7728b378-bd50-4b8e-bdc3-7b1296c41f80",
		"13a99349-64d5-4e37-a932-1f8d1e865f25",
		"e888b785-d059-4d78-b3ec-6508783db812",
		"fcbf8c5a-bf9d-4cc1-8f02-1f0fd2d9a8e0",
		"073c34e0-c23e-4b1c-a0d0-4d822e7169c1",
		"ec1cb340-cc54-4cf3-8bc2-4f3b3b276f6f",
		"dd10d8c1-93cc-4f37-82c9-d98e5a1d973c",
		"316e7f87-46e3-4fa5-9a0c-6a316f06f9a4",
		"22efbb4d-3ed3-4a87-a3d0-72e09a6d9b41",
		"66f6b130-9fc2-45ab-8cb3-8deccf153f04",
		"f0df8ef1-fd91-4d0d-91e4-f4ef4b71954d",
		"7f25dd9e-93cd-46a5-b7c4-2ac4ff8e8e77",
		"27e1dcf5-0f2d-47bc-a7f0-55fd9adfd6f7",
		"5f97b11b-2c46-4b6d-9252-0e84a82f9de4",
		"3a7354e3-6a66-4a12-9d94-34f2817056d6",
		"bc8f2c6e-b36c-4067-91a7-5e047ff38420",
	}

 	audience := []string{"everyone", "followers", "verified"}
	const userAmount = 20
	const minThread = 5
	const maxThread = 50

	for i := 0; i < userAmount; i++ {
		userId, err := uuid.Parse(uuids[i])
		if err != nil {
			zap.L().Error("Failed to parse UUID", zap.Error(err))
			panic(err)
		}
		for j := 0; j < minThread+rand.Intn(maxThread-minThread); j++ {
			thread := model.Thread{}
			err := faker.FakeData(&thread)
			if err != nil {
				zap.L().Error("Failed to generate fake data", zap.Error(err))
				return err
			}

			thread.UserId = userId
			thread.Audience = model.Audience(audience[rand.Intn(len(audience))])
			
			mediaCount := rand.Intn(5)
			for k := 0; k < mediaCount; k++ {
				mediaId := rand.Intn(100)
				thread.Medias = append(thread.Medias, &model.ThreadMedia{
					ThreadId: thread.Id,
					MediaUrl: fmt.Sprintf("https://picsum.photos/id/%d/200/300", mediaId),
					MediaType: model.MediaType("image"),
				})
			}
			
			threadCategory := rand.Intn(4) + 1
			for k := 0; k < threadCategory; k++ {
				categoryId := rand.Intn(len(categories))
				thread.Categories = append(thread.Categories, categories[categoryId])
			}

			err = db.Create(&thread).Error
			if err != nil {
				zap.L().Error("Failed to create thread", zap.Error(err))
				return err
			}
		}
	}
	
	return nil
}