package service

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/community/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityService struct {
	db *gorm.DB
}

func NewCommunityService(db *gorm.DB) *CommunityService {
	return &CommunityService{
		db: db,
	}
}

func (cs *CommunityService) GetCommunities(ctx context.Context, categoryIds []string, query *string, pagination page.Pagination) (*page.Pagination, error) {
	var communities []*model.Community

	db := cs.db.WithContext(ctx).Model(&model.Community{}).Preload("Category")

	if len(categoryIds) > 0 {
		db = db.Where("category_id IN ?", categoryIds)
	}

	if query != nil {
		db = db.Where("name LIKE ?", "%"+*query+"%")
	}

	if err := db.Scopes(page.Paginate(&communities, &pagination, cs.db)).Find(&communities).Error; err != nil {
		return nil, err
	}

	pagination.Rows = communities

	return &pagination, nil
}

func (cs *CommunityService) GetAllCategories(ctx context.Context) ([]*model.CommunityCategory, error) {
	var categories []*model.CommunityCategory
	if err := cs.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (cs *CommunityService) CreateCategory(ctx context.Context, category *model.CommunityCategory) error {
	if err := cs.db.WithContext(ctx).Create(category).Error; err != nil {
		return err
	}
	return nil
}

func (cs *CommunityService) UpdateCategory(ctx context.Context, id uuid.UUID, name string) error {
	var category model.CommunityCategory
	if err := cs.db.WithContext(ctx).First(&category, "id = ?", id).Error; err != nil {
		return err
	}

	category.Name = name
	if err := cs.db.WithContext(ctx).Save(&category).Error; err != nil {
		return err
	}
	return nil
}

func (cs *CommunityService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	if err := cs.db.WithContext(ctx).Delete(&model.CommunityCategory{}, "id = ?", id).Error; err != nil {
		return err
	}
	return nil
}

func (cs *CommunityService) CreateCommunity(ctx context.Context, community *model.Community) error {
	if err := cs.db.WithContext(ctx).Create(community).Error; err != nil {
		return err
	}
	return nil
}

func (cs *CommunityService) GetCommunityById(ctx context.Context, id uuid.UUID) (*model.Community, error) {
	var community model.Community
	if err := cs.db.WithContext(ctx).Preload("Category").First(&community, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &community, nil
}