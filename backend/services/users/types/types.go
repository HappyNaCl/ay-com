package types

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/users/model"
)

type UserService interface {
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	IsUsernameUnique(ctx context.Context, username string) (bool, error)
	GetJwtInfo(ctx context.Context, email string) (*model.User, error)
	GetMiniProfile(ctx context.Context, id string) (*model.User, error)
	GetMiniProfiles(ctx context.Context, ids []string) ([]*model.User, error) 
	GetUserInfo(ctx context.Context, id string) (*model.User, error)
	GetProfile(ctx context.Context, id string) (*model.User, error) 
	GetFollowerCount(ctx context.Context, id string) (int64, error)
	GetFollowingCount(ctx context.Context, id string) (int64, error)
	IsFollowing(ctx context.Context, followerID, userID string) (bool, error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, id string, req *users.UpdateUserRequest) (*users.UpdateUserResponse, error)
	GetProfileByUsername(ctx context.Context, username string) (*model.User, error)
	IsUserExist(ctx context.Context, username string) (bool, error)
	GetTopFollowedUser(ctx context.Context, limit int32) ([]*model.User, error)
	SearchUserProfile(ctx context.Context, query string, limit int64) ([]*model.User, error)
	FollowUser(ctx context.Context, followerID, userID string) (error)
	UnfollowUser(ctx context.Context, followerID, userID string) (error)
	GetEmailByUsername(ctx context.Context, username string) (string, error)
	UpdatePremiumStatus(ctx context.Context, id string) error
	GetNewsletterSubscriber(ctx context.Context) ([]string, error)
	GetFollowingIds(ctx context.Context, userId string) ([]string, error)
	GetUserPrivate(ctx context.Context, id string) (bool, error)
	SetUserPrivate(ctx context.Context, id string, isPrivate bool) error
}