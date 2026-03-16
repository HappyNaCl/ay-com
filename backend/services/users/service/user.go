package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/users/model"
	"github.com/HappyNaCl/tpa-web/backend/services/users/types"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type UserService struct {
	db       *gorm.DB
	redis    *redis.Client
	supabase supabase.SupabaseServiceClient
}

// FollowUser implements types.UserService.
func (s *UserService) FollowUser(ctx context.Context, followerID string, userID string) error {
	var user model.User
	result := s.db.WithContext(ctx).Where("id = ?", userID).First(&user)
	
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("user not found")
	}
	if result.Error != nil {
		return result.Error
	}

	var follower model.User
	result = s.db.WithContext(ctx).Where("id = ?", followerID).First(&follower)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("follower not found")
	}
	if result.Error != nil {
		return result.Error
	}

	err := s.db.Model(&user).Association("Followers").Append(&follower)
	if err != nil {
		return fmt.Errorf("failed to follow user: %w", err)
	}

	key := fmt.Sprintf("user:%s:follower-count", userID)
	count, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		zap.L().Error("Failed to increment follower count in cache", zap.String("user_id", userID), zap.Error(err))
	} else {
		zap.L().Info("Follower count incremented in cache", zap.String("user_id", userID), zap.Int64("count", count))
	}
	if err := s.redis.Expire(ctx, key, 1*time.Hour).Err(); err != nil {
		zap.L().Error("Failed to set expiration for follower count cache", zap.String("user_id", userID), zap.Error(err))
	}

	return nil
}

// UnfollowUser implements types.UserService.
func (s *UserService) UnfollowUser(ctx context.Context, followerID string, userID string) error {
	var user model.User
	result := s.db.WithContext(ctx).Where("id = ?", userID).First(&user)
	
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("user not found")
	}
	if result.Error != nil {
		return result.Error
	}

	var follower model.User
	result = s.db.WithContext(ctx).Where("id = ?", followerID).First(&follower)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("follower not found")
	}
	if result.Error != nil {
		return result.Error
	}

	err := s.db.Model(&user).Association("Followers").Delete(&follower)
	if err != nil {
		return fmt.Errorf("failed to unfollow user: %w", err)
	}

	key := fmt.Sprintf("user:%s:follower-count", userID)
	count, err := s.redis.Decr(ctx, key).Result()
	if err != nil {
		zap.L().Error("Failed to decrement follower count in cache", zap.String("user_id", userID), zap.Error(err))
	} else {
		zap.L().Info("Follower count decremented in cache", zap.String("user_id", userID), zap.Int64("count", count))
	}
	if count < 0 {
		if err := s.redis.Del(ctx, key).Err(); err != nil {
			zap.L().Error("Failed to delete follower count cache", zap.String("user_id", userID), zap.Error(err))	
		}
	}
	
	return nil
}

func NewUserService(db *gorm.DB, redis *redis.Client, sc *grpc.ClientConn) types.UserService {
	return &UserService{
		db:       db,
		redis:    redis,
		supabase: supabase.NewSupabaseServiceClient(sc),
	}
}

func (s *UserService) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	result := s.db.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (s *UserService) IsUsernameUnique(ctx context.Context, username string) (bool, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("id").Where("username = ?", username).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return true, nil
	}
	if result.Error != nil {
		return false, result.Error
	}
	return false, nil
}

func (s *UserService) GetJwtInfo(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("id", "username", "role").Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (s *UserService) GetMiniProfile(ctx context.Context, id string) (*model.User, error) {
	cache, err := s.redis.Get(ctx, "mini-profile:"+id).Bytes()
	if err == nil {
		var user model.User
		if err := json.Unmarshal([]byte(cache), &user); err == nil {
			zap.L().Info("Cache hit", zap.String("user_id", id))
			return &user, nil
		}
		zap.L().Error("Cache data corrupted", zap.String("user_id", id), zap.Error(err))
	}

	var user model.User
	result := s.db.WithContext(ctx).Select("id", "name", "username", "avatar_url", "is_verified").Where("id = ?", id).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if result.Error != nil {
		return nil, result.Error
	}

	jsonData, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}
	err = s.redis.Set(ctx, "mini-profile:"+id, jsonData, 1*time.Hour).Err()
	if err != nil {
		return nil, err
	}

	zap.L().Info("Cache miss", zap.String("user_id", id))
	return &user, nil
}

func (s *UserService) GetMiniProfiles(ctx context.Context, ids []string) ([]*model.User, error) {
	var results []*model.User
	var idsToFetch []string
	zap.L().Info("Fetching mini-profiles", zap.Strings("user_ids", ids))
	for _, id := range ids {
		cacheData, err := s.redis.Get(ctx, "mini-profile:"+id).Bytes()
		if err == nil {
			var user model.User
			if err := json.Unmarshal(cacheData, &user); err == nil {
				results = append(results, &user)
				continue
			}
			zap.L().Error("Cache data corrupted", zap.String("user_id", id), zap.Error(err))
		}
		idsToFetch = append(idsToFetch, id)
	}
	zap.L().Info("Cache miss", zap.Strings("user_ids", idsToFetch))
	if len(idsToFetch) > 0 {
		var dbUsers []model.User
		result := s.db.WithContext(ctx).
			Select("id", "name", "username", "avatar_url", "is_verified").
			Where("id IN ?", idsToFetch).
			Find(&dbUsers)

		if result.Error != nil {
			return nil, result.Error
		}
		zap.L().Info("Fetched from DB", zap.Int("user_count", len(dbUsers)))
		for _, user := range dbUsers {
			userCopy := user
			results = append(results, &userCopy)

			jsonData, err := json.Marshal(user)
			if err == nil {
				err := s.redis.Set(ctx, "mini-profile:"+user.ID.String(), jsonData, time.Hour).Err()
				if err != nil {
					zap.L().Warn("Failed to cache mini-profile", zap.String("user_id", user.ID.String()), zap.Error(err))
				}
			}
		}
	}

	return results, nil
}

func (s *UserService) GetUserInfo(ctx context.Context, id string) (*model.User, error) {
	var user *model.User

	s.db.Select("id", "name", "username", "email").Where("id = ?", id).First(&user)
	if errors.Is(s.db.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if s.db.Error != nil {
		return nil, s.db.Error
	}

	return user, nil
}

func (s *UserService) GetProfile(ctx context.Context, id string) (*model.User, error) {
	var user *model.User

	s.db.Where("id = ?", id).First(&user)
	if errors.Is(s.db.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if s.db.Error != nil {
		return nil, s.db.Error
	}

	return user, nil
}

func (s *UserService) GetFollowerCount(ctx context.Context, id string) (int64, error) {
	key := fmt.Sprintf("user:%s:follower-count", id)

	count, err := s.redis.Get(ctx, key).Int64()
	if err == redis.Nil {
		var result struct {
			Count int64 `gorm:"column:count"`
		}
		err := s.db.
			Table("user_follows").
			Select("COUNT(*) as count").
			Where("user_id = ?", id).
			Scan(&result).Error
		if err != nil {
			return 0, err
		}
		count = result.Count
		err = s.redis.Set(ctx, key, count, 1*time.Hour).Err()

		if err != nil {
			zap.L().Error("Failed to set follower count in cache", zap.String("user_id", id), zap.Error(err))
		} else {
			zap.L().Info("Follower count cached", zap.String("user_id", id), zap.Int64("count", count))
		}

		return count, nil
	} else if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *UserService) GetFollowingCount(ctx context.Context, id string) (int64, error) {
	key := fmt.Sprintf("user:%s:following-count", id)

	count, err := s.redis.Get(ctx, key).Int64()
	if err == redis.Nil {
		var result struct {
			Count int64 `gorm:"column:count"`
		}
		err := s.db.
			Table("user_follows").
			Select("COUNT(*) as count").
			Where("follower_id = ?", id).
			Scan(&result).Error
		if err != nil {
			return 0, err
		}
		count = result.Count
		err = s.redis.Set(ctx, key, count, 1*time.Hour).Err()

		if err != nil {
			zap.L().Error("Failed to set following count in cache", zap.String("user_id", id), zap.Error(err))
		} else {
			zap.L().Info("Following count cached", zap.String("user_id", id), zap.Int64("count", count))
		}

		return count, nil
	} else if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *UserService) IsFollowing(ctx context.Context, followerID, userID string) (bool, error) {
	var count int64

	zap.L().Info("Checking if user is following", zap.String("follower_id", followerID), zap.String("user_id", userID))
	err := s.db.
		Table("user_follows").
		Where("follower_id = ? AND user_id = ?", followerID, userID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *UserService) GetUser(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	result := s.db.WithContext(ctx).Where("id = ?", id).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id string, req *users.UpdateUserRequest) (*users.UpdateUserResponse, error) {
	user, err := s.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.GetName() != "" {
		user.Name = req.GetName()
	}

	if req.GetUsername() != "" {
		user.Username = req.GetUsername()

		if user.Username == req.GetUsername() {

		} else if _, err := s.IsUsernameUnique(ctx, req.GetUsername()); err != nil {
			return nil, errors.New("username already exists")
		}
	}

	if req.GetGender() != "" {
		user.Gender = model.Gender(req.GetGender())
	}

	sctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if req.Avatar != nil {
		if user.AvatarURL != "https://placehold.co/600x400" {
			_, err := s.supabase.DeleteImage(sctx, &supabase.DeleteImageRequest{
				Url: user.AvatarURL,
			})
			if err != nil {
				return nil, err
			}
		}
		avatarRes, err := s.supabase.UploadImage(sctx, &supabase.UploadImageRequest{
			FileData:    req.GetAvatar(),
			FileName:    fmt.Sprintf("avatar%s", req.GetAvatarExtension()),
			FolderPath:  fmt.Sprintf("profile/%s", user.Email),
			ContentType: req.GetAvatarContentType(),
		})

		if err != nil {
			return nil, err
		}

		user.AvatarURL = avatarRes.PublicUrl
	}

	if req.Banner != nil {
		if user.BannerURL != "https://placehold.co/1600x400" {
			_, err := s.supabase.DeleteImage(sctx, &supabase.DeleteImageRequest{
				Url: user.BannerURL,
			})
			if err != nil {
				return nil, err
			}
		}

		bannerRes, err := s.supabase.UploadImage(sctx, &supabase.UploadImageRequest{
			FileData:    req.GetBanner(),
			FileName:    fmt.Sprintf("banner%s", req.GetBannerExtension()),
			FolderPath:  fmt.Sprintf("profile/%s", user.Email),
			ContentType: req.GetBannerContentType(),
		})

		if err != nil {
			return nil, err
		}

		user.BannerURL = bannerRes.PublicUrl
	}

	s.redis.Del(ctx, "mini-profile:"+id)
	err = s.db.WithContext(ctx).Save(user).Error
	if err != nil {
		return nil, err
	}

	jsonData, err := json.Marshal(user)
	if err == nil {
		err := s.redis.Set(ctx, "mini-profile:"+user.ID.String(), jsonData, time.Hour).Err()
		if err != nil {
			zap.L().Warn("Failed to cache mini-profile", zap.String("user_id", user.ID.String()), zap.Error(err))
		}
	}

	zap.L().Info("User updated", zap.String("user_id", id))
	return &users.UpdateUserResponse{
		Message: "User updated successfully",
		Status:  true,
	}, nil
}

func (s *UserService) GetProfileByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("id", "name", "username", "avatar_url", "is_verified").Where("username = ?", username).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (s *UserService) IsUserExist(ctx context.Context, username string) (bool, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("id").Where("username = ?", username).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (s *UserService) GetTopFollowedUser(ctx context.Context, limit int32) ([]*model.User, error) {
	const redisKey = "top_followed_users" // Redis key to store top followed users

	var users []*model.User

	cachedData, err := s.redis.Get(ctx, redisKey).Result()
	if err == nil && cachedData != "" {
		err := json.Unmarshal([]byte(cachedData), &users)
		if err != nil {
			return nil, err
		}
		return users, nil
	}

	err = s.db.Table("users").
		Select("users.id, users.name, users.username, users.avatar_url, users.is_verified, COUNT(user_follows.follower_id) AS followers_count").
		Joins("LEFT JOIN user_follows ON user_follows.user_id = users.id").
		Group("users.id").
		Order("followers_count DESC").
		Limit(int(limit)).
		Scan(&users).Error

	if err != nil {
		return nil, err
	}

	usersJSON, err := json.Marshal(users)
	if err != nil {
		return nil, err
	}

	err = s.redis.Set(ctx, redisKey, usersJSON, 10*time.Minute).Err()
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s *UserService) SearchUserProfile(ctx context.Context, query string, limit int64) ([]*model.User, error) {
	var users []*model.User
	var err error

	if limit == -1 {
		err = s.db.Raw(`
		SELECT 
			u.id, u.name, u.username, u.avatar_url, u.is_verified, u.bio,
			COUNT(f.follower_id) AS follower_count
		FROM users u
		LEFT JOIN user_follows f ON u.id = f.user_id
		GROUP BY u.id
		ORDER BY damerau_levenshtein(u.name, ?) ASC, COUNT(f.follower_id) DESC
		`, query).Scan(&users).Error
	} else {
		err = s.db.Raw(`
		SELECT 
			u.id, u.name, u.username, u.avatar_url, u.is_verified, u.bio,
			COUNT(f.follower_id) AS follower_count
		FROM users u
		LEFT JOIN user_follows f ON u.id = f.user_id
		GROUP BY u.id
		ORDER BY damerau_levenshtein(u.name, ?) ASC, COUNT(f.follower_id) DESC
		LIMIT ?
		`, query, limit).Scan(&users).Error
	}

	if err != nil {
		return nil, err
	}

	return users, nil
}


func (s *UserService) GetEmailByUsername(ctx context.Context, username string) (string, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("email").Where("username = ?", username).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return "", errors.New("user not found")
	}
	if result.Error != nil {
		return "", result.Error
	}

	return user.Email, nil
}

func (s *UserService) UpdatePremiumStatus(ctx context.Context, id string) error {
	var user model.User
	result := s.db.WithContext(ctx).Where("id = ?", id).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("user not found")
	}
	if result.Error != nil {
		return result.Error
	}

	user.IsVerified = true

	err := s.db.WithContext(ctx).Save(&user).Error
	if err != nil {
		return err
	}

	key := fmt.Sprintf("mini-profile:%s", id)
	if err := s.redis.Del(ctx, key).Err(); err != nil {
		zap.L().Error("Failed to delete mini-profile cache after updating premium status", zap.String("user_id", id), zap.Error(err))
	} else {
		zap.L().Info("Mini-profile cache deleted after updating premium status", zap.String("user_id", id))
	}

	return nil
}

func (s *UserService) GetNewsletterSubscriber(ctx context.Context) ([]string, error) {
	var emails []string
	err := s.db.Table("users").Select("email").Where("subscribed_to_newsletter = ?", true).Scan(&emails).Error
	if err != nil {
		return nil, err
	}
	return emails, nil
}

func (s *UserService) GetFollowingIds(ctx context.Context, userId string) ([]string, error){
	var user *model.User
	if err := s.db.Preload("Following").First(&user, "id = ?", userId).Error; err != nil {
		log.Fatalf("Failed to load user with following: %v", err)
		return nil, err
	}
	
	var ids []string 
	for _, followingUser := range user.Following {
		ids = append(ids, followingUser.ID.String())
	}
	
	return ids, nil
}

func (s *UserService) GetUserPrivate(ctx context.Context, id string) (bool, error) {
	var user model.User
	result := s.db.WithContext(ctx).Select("is_private").Where("id = ?", id).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return false, errors.New("user not found")
	}
	if result.Error != nil {
		return false, result.Error
	}

	return user.IsPrivate, nil
}

func (s *UserService) SetUserPrivate(ctx context.Context, id string, isPrivate bool) error {
	var user model.User
	result := s.db.WithContext(ctx).Where("id = ?", id).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("user not found")
	}
	if result.Error != nil {
		return result.Error
	}

	user.IsPrivate = isPrivate

	err := s.db.WithContext(ctx).Save(&user).Error
	if err != nil {
		return err
	}
	return nil
}