package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/types"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ThreadService struct {
	db *gorm.DB
	redis *redis.Client
}

func NewThreadService(db *gorm.DB, redis *redis.Client) types.ThreadService {
	return &ThreadService{
		db:    db,
		redis: redis,
	}
}

func (s *ThreadService) CreateThread(ctx context.Context, thread *model.Thread) error {
	re := regexp.MustCompile(`#\w+`)
	rawHashtags := re.FindAllString(thread.Content, -1)

	seen := make(map[string]bool)
	var hashtagModels []*model.Tag

	for _, raw := range rawHashtags {
		tagText := strings.ToLower(raw[1:]) 
		if seen[tagText] {
			continue 
		}
		seen[tagText] = true

		s.redis.ZIncrBy(ctx, "top_tags", 1, tagText)

		var tag model.Tag
		if err := s.db.Where("tag = ?", tagText).FirstOrCreate(&tag, model.Tag{Tag: tagText}).Error; err != nil {
			return err
		}

		hashtagModels = append(hashtagModels, &tag)
	}

	thread.Tags = hashtagModels

	if err := s.db.Create(thread).Error; err != nil {
		return err
	}

	return nil
}

func (s *ThreadService) GetGlobalThread(ctx context.Context, p page.Pagination) (*page.Pagination, error) {
	var threads []*model.Thread

	query := s.db.Preload("Medias").Where("replying_to IS NULL")
	query.Scopes(page.Paginate(threads, &p, s.db)).Find(&threads)

	p.Rows = threads
	
	return &p, nil
}

func (s *ThreadService) GetFollowerThreads(ctx context.Context, p page.Pagination, followerIds []string) (*page.Pagination, error){
	var threads []*model.Thread

	query := s.db.Preload("Medias").Where("replying_to IS NULL").Where("user_id IN ?", followerIds)
	query.Scopes(page.Paginate(threads, &p, s.db)).Find(&threads)

	p.Rows = threads
	
	return &p, nil
}

func (s *ThreadService) GetThreadDetails(ctx context.Context, id string) (*model.Thread, error){
	var thread model.Thread

	err := s.db.Preload("Medias").Preload("Replies").Preload("Replies.Medias").Where("id = ?", id).First(&thread).Error
	if err != nil {
		return nil, err
	}

	return &thread, nil
}

func (s *ThreadService) GetThreadInfoByID(ctx context.Context, id string) (*model.Thread, error) {
	var thread model.Thread

	err := s.db.Select("id, user_id, content").Where("id = ?", id).First(&thread).Error
	if err != nil {
		return nil, err
	}
	
	return &thread, nil
}

func (s *ThreadService) GetUserThreads(ctx context.Context, userID string) ([]*model.Thread, error){
	var threads []*model.Thread

	err := s.db.Preload("Medias").
	Where("user_id = ?", userID).
	Order("is_pinned DESC, created_at DESC").
	Find(&threads).Error

	if err != nil {
		return nil, err
	}

	return threads, nil
}

func (s *ThreadService) GetUserReplies(ctx context.Context, userID string) ([]*model.Thread, error){
	var threads []*model.Thread

	err := s.db.Preload("Medias").
	Where("user_id = ? AND replying_to IS NOT NULL", userID).
	Order("is_pinned DESC, created_at DESC").
	Find(&threads).Error
	if err != nil {
		return nil, err
	}

	return threads, nil
}

func (s *ThreadService) GetThreadByIds(ctx context.Context, ids []string) ([]*model.Thread, error) {
	var threads []*model.Thread

	err := s.db.Preload("Medias").Where("id IN ?", ids).Find(&threads).Error
	if err != nil {
		return nil, err
	}

	threadMap := make(map[string]*model.Thread, len(threads))
	for _, thread := range threads {
		threadMap[thread.Id.String()] = thread
	}
	
	orderedThreads := make([]*model.Thread, 0, len(ids))
	for _, id := range ids {
		if thread, ok := threadMap[id]; ok {
			orderedThreads = append(orderedThreads, thread)
		}
	}

	return orderedThreads, nil
}

func (s *ThreadService) GetThreadsByTag(ctx context.Context, tagName string) ([]string, error) {
	var threadIDs []string
	
	err := s.db.WithContext(ctx).
		Table("threads").
		Select("threads.id").
		Joins("JOIN thread_tags ON thread_tags.thread_id = threads.id").
		Joins("JOIN tags ON tags.id = thread_tags.tag_id").
		Where("tags.tag = ?", tagName).
		Scan(&threadIDs).Error

	if err != nil {
		return nil, err
	}

	return threadIDs, nil
}

func (s *ThreadService) SearchRelatedThread(ctx context.Context, query string, sorted bool, categoriesParam []string) ([]*model.Thread, error) {
	var threads []*model.Thread
	zap.L().Info("searching threads", zap.String("query", query), zap.Bool("sorted", sorted), zap.Strings("categoriesParam", categoriesParam))

	var categories []uuid.UUID
	for _, categoryStr := range categoriesParam {
		if categoryStr == "" {
			continue
		}
		parsedUUID, err := uuid.Parse(categoryStr)
		if err != nil {
			zap.L().Debug(categoryStr)
			return nil, errors.New("invalid UUID format in categories")
		}
		categories = append(categories, parsedUUID)
	}

	queryLike := "%" + query + "%"
	var err error

	if sorted {
		if len(categories) == 0 {
			err = s.db.Raw(`
				SELECT t.*
				FROM threads t
				WHERE t.content LIKE ?
				ORDER BY t.created_at DESC, damerau_levenshtein(t.content, ?) ASC
			`, queryLike, query).Scan(&threads).Error
		} else {
			err = s.db.Raw(`
				SELECT DISTINCT t.*
				FROM threads t
				JOIN thread_categories_threads tct ON t.id = tct.thread_id
				JOIN thread_categories tc ON tct.thread_category_id = tc.id
				WHERE t.content LIKE ? AND tc.id IN (?)
				ORDER BY t.created_at DESC, damerau_levenshtein(t.content, ?) ASC
			`, queryLike, categories, query).Scan(&threads).Error
		}

		if err != nil {
			return nil, err
		}

		for _, thread := range threads {
			s.db.Model(thread).Association("Medias").Find(&thread.Medias)
		}
	} else {
		tx := s.db.Preload("Medias").Where("content LIKE ?", queryLike)

		if len(categories) > 0 {
			tx = tx.Joins("JOIN thread_categories_threads tct ON threads.id = tct.thread_id").
				Joins("JOIN thread_categories tc ON tct.thread_category_id = tc.id").
				Where("tc.id IN (?)", categories).
				Group("threads.id")
		}

		err = tx.Find(&threads).Error
		if err != nil {
			return nil, err
		}
	}

	return threads, nil
}

func (s *ThreadService) PinThread(ctx context.Context, userId, threadId uuid.UUID) (error) {
	var thread *model.Thread
	err := s.db.Where("id = ?", threadId).Find(&thread).Error
	if err != nil {
		return err
	}

	if thread.UserId != userId {
		return errors.New("user is not the owner of this thread")
	}

	err = s.db.Model(&thread).Update("is_pinned", true).Error
	if err != nil {
		return err
	}

	return nil
}

func (s *ThreadService) UnpinThread(ctx context.Context, userId, threadId uuid.UUID) (error) {
	var thread *model.Thread
	err := s.db.Where("id = ?", threadId).Find(&thread).Error
	if err != nil {
		return err
	}

	if thread.UserId != userId {
		return errors.New("user is not the owner of this thread")
	}

	err = s.db.Model(&thread).Update("is_pinned", false).Error
	if err != nil {
		return err
	}

	return nil
}
func (s *ThreadService) DeleteThread(ctx context.Context, userId, threadId uuid.UUID) error {
	var thread *model.Thread
	err := s.db.Where("id = ?", threadId).First(&thread).Error
	if err != nil {
		return err
	}

	if thread.UserId != userId {
		return errors.New("user is not the owner of this thread")
	}

	err = s.db.Model(&thread).Association("Categories").Clear()
	if err != nil {
		return err
	}

	err = s.db.Where("thread_id = ?", threadId).Delete(&model.ThreadMedia{}).Error
	if err != nil {
		return err
	}

	err = s.db.Delete(&thread).Error
	if err != nil {
		return err
	}
	return nil
}