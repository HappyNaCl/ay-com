package factory

import (
	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/google/uuid"
)

type ThreadCategoryFactory struct {}

func NewThreadCategoryFactory() *ThreadCategoryFactory {
	return &ThreadCategoryFactory{}
}

func (f ThreadCategoryFactory) CreateThreadCategories(ids []string) ([]model.ThreadCategory) {
	categories := make([]model.ThreadCategory, len(ids))
	for i, id := range ids {
		categories[i] = model.ThreadCategory{
			Id: uuid.MustParse(id),
		}
	}
	return categories
}

func (f ThreadCategoryFactory) CreateThreadCategory(id string) model.ThreadCategory {
	category := model.ThreadCategory{
		Id: uuid.MustParse(id),
	}
	return category
}
