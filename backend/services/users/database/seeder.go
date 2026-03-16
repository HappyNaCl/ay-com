package database

import (
	"math/rand/v2"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/users/model"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {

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

	emails := []string{
		"yuyu@gmail.com",
		"titi@gmail.com",
		"yoyo@gmail.com",
		"toto@gmail.com",
		"yuyuforgor@gmail.com",
	}

	const userAmount = 20
	
	for i := 0; i < userAmount; i++ {
		genderRng := rand.IntN(10) % 2 == 0
		var gender string
		if genderRng {
			gender = "male"
		} else {
			gender = "female"
		}

		dobStr := faker.Timestamp()
		dob, err := time.Parse("2006-01-02 15:04:05", dobStr)
		if err != nil {
			panic(err)
		}
		user := model.User{}

		err = faker.FakeData(&user)
		
		user.ID = uuid.MustParse(uuids[i])
		user.IsVerified = false
		user.Gender = model.Gender(gender)
		user.SubscribedToNewsletter = true
		user.AvatarURL = "https://placehold.co/600x400"
		user.BannerURL = "https://placehold.co/1600x400"
		user.DateOfBirth = dob

		if err != nil {
			panic(err)
		}

		if i >= 15 {
			user.Email = emails[i%len(emails)]
			user.Role = "admin"
		}

		err = db.Create(&user).Error
		if err != nil {
			panic(err)
		}
	}

	const randomUsers = 100
	for i := 0; i < randomUsers; i++ {
		genderRng := rand.IntN(10) % 2 == 0
		var gender string
		if genderRng {
			gender = "male"
		} else {
			gender = "female"
		}

		dobStr := faker.Timestamp()
		dob, err := time.Parse("2006-01-02 15:04:05", dobStr)
		if err != nil {
			panic(err)
		}
		user := model.User{}

		err = faker.FakeData(&user)
		
		user.ID = uuid.New()
		user.IsVerified = rand.IntN(10)%2 == 0
		user.SubscribedToNewsletter = false
		user.Gender = model.Gender(gender)
		user.AvatarURL = "https://placehold.co/600x400"
		user.BannerURL = "https://placehold.co/1600x400"
		user.DateOfBirth = dob

		if err != nil {
			panic(err)
		}

		err = db.Create(&user).Error
		if err != nil {
			panic(err)
		}
	}

	// Fetch all users after they've been inserted
	var users []model.User
	if err := db.Find(&users).Error; err != nil {
		panic(err)
	}

	// Randomly assign followers/following
	for i := range users {
		followerCount := rand.IntN(5) + 1 // 1 to 5 followers

		for j := 0; j < followerCount; j++ {
			followIndex := rand.IntN(len(users))
			if users[followIndex].ID == users[i].ID {
				continue // skip self-follow
			}

			// Manually create join row
			err := db.Exec(`
				INSERT INTO user_follows (user_id, follower_id)
				VALUES (?, ?)
				ON CONFLICT DO NOTHING
			`, users[i].ID, users[followIndex].ID).Error

			if err != nil {
				panic(err)
			}
		}
	}

	return nil
}