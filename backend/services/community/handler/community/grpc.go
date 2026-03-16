package handler

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/community"
	"github.com/HappyNaCl/tpa-web/backend/services/community/model"
	"github.com/HappyNaCl/tpa-web/backend/services/community/service"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)


type CommunityGrpcHandler struct {
	communityService *service.CommunityService

	community.UnimplementedCommunityServiceServer
}

func NewCommunityGrpcHandler(grpc *grpc.Server, communityService *service.CommunityService) {
	grpcHandler := &CommunityGrpcHandler{
		communityService: communityService,
	}

	community.RegisterCommunityServiceServer(grpc, grpcHandler)
}

func (h *CommunityGrpcHandler) CreateCommunityCategory(ctx context.Context, req *community.CreateCommunityCategoryRequest) (*community.CreateCommunityCategoryResponse, error) {
	category := &model.CommunityCategory{
		Name: req.Name,
	}

	if err := h.communityService.CreateCategory(ctx, category); err != nil {
		return nil, err
	}

	return &community.CreateCommunityCategoryResponse{
		Message: "success",
	}, nil
}

func (h *CommunityGrpcHandler) GetCommunityCategories(ctx context.Context, req *community.GetCommunityCategoriesRequest) (*community.GetCommunityCategoriesResponse, error) {
	categories, err := h.communityService.GetAllCategories(ctx)
	if err != nil {
		return nil, err
	}

	var grpcCategories []*community.CommunityCategory
	for _, category := range categories {
		grpcCategories = append(grpcCategories, &community.CommunityCategory{
			Id:   category.Id.String(),
			Name: category.Name,
		})
	}

	return &community.GetCommunityCategoriesResponse{
		Categories: grpcCategories,
	}, err
}

func (h *CommunityGrpcHandler) UpdateCommunityCategory(ctx context.Context, req *community.UpdateCommunityCategoryRequest) (*community.UpdateCommunityCategoryResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, err
	}

	if err := h.communityService.UpdateCategory(ctx, id, req.Name); err != nil {
		return nil, err
	}

	return &community.UpdateCommunityCategoryResponse{
		Message: "success",
	}, nil
}

func (h *CommunityGrpcHandler) DeleteCommunityCategory(ctx context.Context, req *community.DeleteCommunityCategoryRequest) (*community.DeleteCommunityCategoryResponse, error) {
	id, err := uuid.Parse(req.CategoryId)
	if err != nil {
		return nil, err
	}

	if err := h.communityService.DeleteCategory(ctx, id); err != nil {
		return nil, err
	}

	return &community.DeleteCommunityCategoryResponse{
		Message: "success",
	}, nil
}

func (h *CommunityGrpcHandler) GetCommunities(ctx context.Context, req *community.GetCommunitiesRequest) (*community.GetCommunitiesResponse, error) {
	p := page.Pagination{
		Limit: int(req.Limit),
		Page: int(req.Page),
	}

	pagination, err := h.communityService.GetCommunities(ctx, req.Category, req.Query, p)
	if err != nil {
		return nil, err
	}

	var grpcCommunities []*community.Community
	for _, com := range pagination.Rows.([]*model.Community) {
		grpcCommunities = append(grpcCommunities, &community.Community{
			Id:          com.Id.String(),
			Name:        com.Name,
			Description: com.Description,
			Category:  	 com.Category.Name,
			BannerUrl: 	 com.BannerUrl,
			LogoUrl:   	 com.LogoUrl,
			Rules: 	 	 com.Rules,
		})
	}

	res := &community.GetCommunitiesResponse{
		Communities: grpcCommunities,
		TotalPages:  int64(pagination.TotalPages),
	}

	return res, nil
}

func (h *CommunityGrpcHandler) CreateCommunity(ctx context.Context, req *community.CreateCommunityRequest) (*community.CreateCommunityResponse, error) {
	communityModel := &model.Community{
		Name:        req.Community.Name,
		Description: req.Community.Description,
		BannerUrl:   req.Community.BannerUrl,
		LogoUrl:     req.Community.LogoUrl,
		Rules:       req.Community.Rules,
		CategoryId:  uuid.Must(uuid.Parse(req.Community.CategoryId)),
	}

	if err := h.communityService.CreateCommunity(ctx, communityModel); err != nil {
		return nil, err
	}

	return &community.CreateCommunityResponse{
		Message: "success",
	}, nil
}

func (h *CommunityGrpcHandler) GetCommunityById(ctx context.Context, req *community.GetCommunityByIdRequest) (*community.GetCommunityByIdResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, err
	}

	communityModel, err := h.communityService.GetCommunityById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &community.GetCommunityByIdResponse{
		Community: &community.Community{
			Id:          communityModel.Id.String(),
			Name:        communityModel.Name,
			Description: communityModel.Description,
			BannerUrl:   communityModel.BannerUrl,
			LogoUrl:     communityModel.LogoUrl,
			Rules:       communityModel.Rules,
			Category:    communityModel.Category.Name,
		},
	}, nil
}