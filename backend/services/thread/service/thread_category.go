package service

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/types"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ThreadCategoryService struct {
	db *gorm.DB
	redis *redis.Client
}

func NewThreadCategoryService(db *gorm.DB, redis *redis.Client) types.ThreadCategoryService {
	return &ThreadCategoryService{
		db: db,
		redis: redis,
	}
}

func (s ThreadCategoryService) GetThreadCategories(ctx context.Context) ([]*model.ThreadCategory, error){
	var categories []*model.ThreadCategory

	res := s.db.WithContext(ctx).Find(&categories)
	if res.Error != nil {
		return nil, res.Error
	}

	return categories, nil
}

func (s ThreadCategoryService) UpdateThreadCategory(ctx context.Context, id uuid.UUID, category string) (*model.ThreadCategory, error) {
	var threadCategory model.ThreadCategory

	res := s.db.WithContext(ctx).Model(&threadCategory).Where("id = ?", id).Update("name", category)
	if res.Error != nil {
		return nil, res.Error
	}

	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	threadCategory.Id = id
	threadCategory.Name = category

	return &threadCategory, nil
}

func (s ThreadCategoryService) CreateThreadCategory(ctx context.Context, name string) (*model.ThreadCategory, error) {
	threadCategory := &model.ThreadCategory{
		Name: name,
	}

	res := s.db.WithContext(ctx).Create(threadCategory)
	if res.Error != nil {
		return nil, res.Error
	}

	return threadCategory, nil
}

func (s ThreadCategoryService) DeleteThreadCategory(ctx context.Context, id uuid.UUID) error {
	res := s.db.WithContext(ctx).Delete(&model.ThreadCategory{}, id)
	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}