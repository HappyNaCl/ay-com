package handler

import (
	"context"
	"errors"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/users/factory"
	"github.com/HappyNaCl/tpa-web/backend/services/users/types"
	"google.golang.org/grpc"
)

type UserGrpcHandler struct {
	service types.UserService

	users.UnimplementedUserServiceServer
}

func NewGrpcUserService(grpc *grpc.Server, service types.UserService){
	gRPCHandler := &UserGrpcHandler{
		service: service,
	}

	users.RegisterUserServiceServer(grpc, gRPCHandler)
}

func (h *UserGrpcHandler) CreateUser(ctx context.Context, req *users.CreateUserRequest) (*users.CreateUserResponse, error) {
	userFactory := factory.NewUserFactory()
	userModel, err := userFactory.GetUser(req)

	if err != nil {
		return nil, err
	}

	user, err := h.service.CreateUser(ctx, userModel)

	if err != nil {
		return nil, err
	}

	return &users.CreateUserResponse{
		Id: user.ID.String(),
		Email: user.Email,
		Role: user.Role,
		IsVerified: user.IsVerified,
	}, nil
}

func (h *UserGrpcHandler) IsUsernameUnique(ctx context.Context, req *users.IsUsernameUniqueRequest) (*users.IsUsernameUniqueResponse, error) {
	username := req.GetUsername()
	isUnique, err := h.service.IsUsernameUnique(ctx, username)

	if err != nil {
		return nil, err
	}

	return &users.IsUsernameUniqueResponse{
		IsUnique: isUnique,
	}, nil
}

func (h* UserGrpcHandler) GetJwtInfo(ctx context.Context, req *users.GetJwtInfoRequest) (*users.GetJwtInfoResponse, error) {
	email := req.GetEmail()
	user, err := h.service.GetJwtInfo(ctx, email)

	if err != nil {
		return nil, err
	}

	return &users.GetJwtInfoResponse{
		Id: user.ID.String(),
		Username: user.Username,
		Role: user.Role,
	}, nil
}

func (h* UserGrpcHandler) GetMiniProfile(ctx context.Context, req *users.GetMiniProfileRequest) (*users.GetMiniProfileResponse, error) {
	id := req.GetId()
	user, err := h.service.GetMiniProfile(ctx, id)

	if err != nil {
		return nil, err
	}

	return &users.GetMiniProfileResponse{
		Profile: &users.MiniProfile{
			Name: user.Name,
			Username: user.Username,
			AvatarUrl: user.AvatarURL,
			IsVerified: user.IsVerified,
		},
	}, nil
}

func (h* UserGrpcHandler) GetMiniProfiles(ctx context.Context, req *users.GetMiniProfilesRequest) (*users.GetMiniProfilesResponse, error) {
	ids := req.GetIds()
	userArr, err := h.service.GetMiniProfiles(ctx, ids)

	if err != nil {
		return nil, err
	}

	var miniProfiles []*users.MiniProfile

	for _, user := range userArr {
		miniProfiles = append(miniProfiles, &users.MiniProfile{
			Id: user.ID.String(),
			Name: user.Name,
			Username: user.Username,
			AvatarUrl: user.AvatarURL,
			IsVerified: user.IsVerified,
		})
	}

	return &users.GetMiniProfilesResponse{
		Profiles: miniProfiles,
	}, nil
}

func (h* UserGrpcHandler) GetUserInfo(ctx context.Context, req *users.GetUserInfoRequest) (*users.GetUserInfoResponse, error) {
	id := req.GetId()
	if id == "" {
		return nil, errors.New("empty id")
	}
	
	user, err := h.service.GetUserInfo(ctx, id)

	if err != nil {
		return nil, err
	}

	return &users.GetUserInfoResponse{
		Id: user.ID.String(),
		Name: user.Name,
		Username: user.Username,
		Email: user.Email,
	}, nil
}

func (h *UserGrpcHandler) GetProfile(ctx context.Context, req *users.GetProfileRequest) (*users.GetProfileResponse, error) {
	id := req.GetTargetId()
	if id == "" {
		return nil, errors.New("empty id")
	}

	user, err := h.service.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}

	followerCount, err := h.service.GetFollowerCount(ctx, id)
	if err != nil {
		return nil, err
	}

	followingCount, err := h.service.GetFollowingCount(ctx, id)
	if err != nil {
		return nil, err
	}

	isFollowing, err := h.service.IsFollowing(ctx, req.UserId, req.TargetId)
	if err != nil {
		return nil, err
	}

	profileRes := &users.GetProfileResponse{
		Id: user.ID.String(),
		Name: user.Name,
		Username: user.Username,
		AvatarUrl: user.AvatarURL,
		BannerUrl: user.BannerURL,
		Bio: user.Bio,
		Dob: user.DateOfBirth.Unix(),
		Email: user.Email,
		CreatedAt: user.CreatedAt.Unix(),
		IsPrivate: user.IsPrivate,
		IsVerified: user.IsVerified,
		FollowerCount: followerCount,
		FollowingCount: followingCount,
		IsFollowing: isFollowing,
	}
	return profileRes, nil
}

func (h *UserGrpcHandler) UpdateUser(ctx context.Context, req *users.UpdateUserRequest) (*users.UpdateUserResponse, error) {
	id := req.GetId()
	if id == "" {
		return nil, errors.New("empty id")
	}
	res, err := h.service.UpdateUser(ctx, id, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (h *UserGrpcHandler) GetProfileByUsername(ctx context.Context, req *users.GetProfileByUsernameRequest) (*users.GetProfileByUsernameResponse, error) {
	username := req.GetUsername()
	if username == "" {
		return nil, errors.New("empty username")
	}

	user, err := h.service.GetProfileByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	profileRes := &users.GetProfileByUsernameResponse{
		Id: user.ID.String(),
		Name: user.Name,
		Username: user.Username,
		AvatarUrl: user.AvatarURL,
	}
	return profileRes, nil
}

func (h *UserGrpcHandler) IsUserExists(ctx context.Context, req *users.IsUserExistsRequest) (*users.IsUserExistsResponse, error) {
	username := req.GetUsername()
	if username == "" {
		return nil, errors.New("empty username")
	}

	user, err := h.service.IsUserExist(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	return &users.IsUserExistsResponse{
		Exists: user,
	}, nil
}

func (h *UserGrpcHandler) GetTopFollowerAccount(ctx context.Context, req *users.GetTopFollowerAccountRequest) (*users.GetTopFollowerAccountResponse, error) {
	limit := req.GetLimit()
	if limit == 0 {
		limit = 3
	}

	userRes, err := h.service.GetTopFollowedUser(ctx, limit)
	if err != nil {
		return nil, err
	}

	var miniProfiles []*users.MiniProfile

	for _, user := range userRes {
		miniProfiles = append(miniProfiles, &users.MiniProfile{
			Id: user.ID.String(),
			Name: user.Name,
			Username: user.Username,
			AvatarUrl: user.AvatarURL,
			IsVerified: user.IsVerified,
		})
	}

	return &users.GetTopFollowerAccountResponse{
		Profiles: miniProfiles,
	}, nil
}

func (h* UserGrpcHandler) SearchUserProfile(ctx context.Context, req *users.SearchUserProfileRequest) (*users.SearchUserProfileResponse, error) {
	query := req.GetQuery()
	if query == "" {
		return nil, errors.New("empty query")
	}

	userRes, err := h.service.SearchUserProfile(ctx, query, req.Limit)
	if err != nil {
		return nil, err
	}

	var miniProfiles []*users.MiniProfile

	for _, user := range userRes {
		miniProfiles = append(miniProfiles, &users.MiniProfile{
			Id: user.ID.String(),
			Name: user.Name,
			Username: user.Username,
			AvatarUrl: user.AvatarURL,
			IsVerified: user.IsVerified,
			Bio: user.Bio,
		})
	}

	return &users.SearchUserProfileResponse{
		Profiles: miniProfiles,
	}, nil
}

func (h *UserGrpcHandler) FollowUser(ctx context.Context, req *users.FollowUserRequest) (*users.FollowUserResponse, error) {
	followerID := req.GetTargetId()
	userID := req.GetUserId()

	if followerID == "" || userID == "" {
		return nil, errors.New("follower ID or user ID is empty")
	}

	err := h.service.FollowUser(ctx, followerID, userID)
	if err != nil {
		return nil, err
	}

	return &users.FollowUserResponse{}, nil
}

func (h *UserGrpcHandler) UnfollowUser(ctx context.Context, req *users.UnfollowUserRequest) (*users.UnfollowUserResponse, error) {
	followerID := req.GetTargetId()
	userID := req.GetUserId()

	if followerID == "" || userID == "" {
		return nil, errors.New("follower ID or user ID is empty")
	}

	err := h.service.UnfollowUser(ctx, followerID, userID)
	if err != nil {
		return nil, err
	}

	return &users.UnfollowUserResponse{}, nil
}

func (h *UserGrpcHandler) GetEmailByUsername(ctx context.Context, req *users.GetEmailByUsernameRequest) (*users.GetEmailByUsernameResponse, error) {
	username := req.GetUsername()
	if username == "" {
		return nil, errors.New("empty username")
	}

	email, err := h.service.GetEmailByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return &users.GetEmailByUsernameResponse{
		Email: email,
	}, nil
}

func (h *UserGrpcHandler) UpdatePremiumStatus(ctx context.Context, req *users.UpdatePremiumStatusRequest) (*users.UpdatePremiumStatusResponse, error) {
	id := req.UserId
	if id == "" {
		return nil, errors.New("empty id")
	}

	err := h.service.UpdatePremiumStatus(ctx, id)
	if err != nil {
		return nil, err
	}

	return &users.UpdatePremiumStatusResponse{
		Message: "success",
	}, nil
}

func (h *UserGrpcHandler) GetNewsletterSubscriber(ctx context.Context, req *users.GetNewsletterSubscriberRequest) (*users.GetNewsletterSubscriberResponse, error) {
	subscriberEmails, err := h.service.GetNewsletterSubscriber(ctx)
	if err != nil {
		return nil, err
	}

	return &users.GetNewsletterSubscriberResponse{
		Emails: subscriberEmails,
	}, nil
}

func (h *UserGrpcHandler) GetFollowingId(ctx context.Context, req *users.GetFollowingIdRequest) (*users.GetFollowingIdResponse, error){
	followingIds, err := h.service.GetFollowingIds(ctx, req.UserId)
	if err != nil {
		return nil, err 
	}

	return &users.GetFollowingIdResponse{
		Ids: followingIds,
	}, nil
}

func (h *UserGrpcHandler) GetUserPrivate(ctx context.Context, req *users.GetUserPrivateRequest) (*users.GetUserPrivateResponse, error) {
	id := req.UserId
	if id == "" {
		return nil, errors.New("empty id")
	}

	isPrivate, err := h.service.GetUserPrivate(ctx, id)
	if err != nil {
		return nil, err
	}

	return &users.GetUserPrivateResponse{
		IsPrivate: isPrivate,
	}, nil
}

func (h *UserGrpcHandler) UpdateUserPrivate(ctx context.Context, req *users.UpdateUserPrivateRequest) (*users.UpdateUserPrivateResponse, error) {
	id := req.UserId
	if id == "" {
		return nil, errors.New("empty id")
	}

	err := h.service.SetUserPrivate(ctx, id, req.IsPrivate)
	if err != nil {
		return nil, err
	}

	return &users.UpdateUserPrivateResponse{
		Message: "success",
	}, nil
}