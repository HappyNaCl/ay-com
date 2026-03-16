package types

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/google/uuid"
)

type ThreadService interface {
	CreateThread(ctx context.Context, thread *model.Thread) error
	GetGlobalThread(ctx context.Context, p page.Pagination) (*page.Pagination, error)
	GetThreadInfoByID(ctx context.Context, id string) (*model.Thread, error)
	GetThreadDetails(ctx context.Context, id string) (*model.Thread, error)
	GetUserThreads(ctx context.Context, userID string) ([]*model.Thread, error)
	GetUserReplies(ctx context.Context, userID string) ([]*model.Thread, error)
	GetThreadByIds(ctx context.Context, ids []string) ([]*model.Thread, error)
	GetThreadsByTag(ctx context.Context, tagName string) ([]string, error) 
	SearchRelatedThread(ctx context.Context, query string, sorted bool, categories []string) ([]*model.Thread, error)
	PinThread(ctx context.Context, userId, threadId uuid.UUID) (error)
	UnpinThread(ctx context.Context, userId, threadId uuid.UUID) (error)
	DeleteThread(ctx context.Context, userId, threadId uuid.UUID) (error) 
	GetFollowerThreads(ctx context.Context, p page.Pagination, followerIds []string) (*page.Pagination, error)
}

type ThreadCategoryService interface {
	CreateThreadCategory(ctx context.Context, name string) (*model.ThreadCategory, error);
	// IsCategoryExists(ctx context.Context, id string) error;
	GetThreadCategories(ctx context.Context) ([]*model.ThreadCategory, error)
	UpdateThreadCategory(ctx context.Context, id uuid.UUID, category string) (*model.ThreadCategory, error)
	DeleteThreadCategory(ctx context.Context, id uuid.UUID) error
	// UpdateThreadCategory(ctx context.Context, id string, name string) error
}

type ThreadMediaService interface {
	UploadThreadMedia(ctx context.Context, threadId uuid.UUID, medias []*thread.MediaInput) ([]*model.ThreadMedia, error)
	GetThreadMedia(ctx context.Context, userId string) ([]*model.ThreadMedia, error)
	GetRelatedMedia(ctx context.Context, p page.Pagination,  query string) (*page.Pagination, error)
}


type TagService interface {
	GetTopTags(ctx context.Context, n int) ([]*model.TopTags, error)
}
