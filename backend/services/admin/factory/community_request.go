package factory

import (
	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"github.com/google/uuid"
)

type CommunityRequestFactory struct {}

func NewCommunityRequestFactory() *CommunityRequestFactory {
	return &CommunityRequestFactory{}
}

func (f *CommunityRequestFactory) CreateCommunityRequest(id uuid.UUID, name, logoUrl, description, bannerUrl, rules string, categoryId string) (*model.CommunityRequest, error) {
	categoryUUID, err := uuid.Parse(categoryId)
	if err != nil {
		return nil, err
	}

	return &model.CommunityRequest{
		Id:          id,
		Name:        name,
		LogoUrl:     logoUrl,
		Description: description,
		BannerUrl:   bannerUrl,
		Rules:       rules,
		CategoryId:  categoryUUID,
	}, nil
}