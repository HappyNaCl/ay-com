package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/interaction/model"
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/types"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookmarkService struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewBookmarkService(db *gorm.DB, redis *redis.Client) types.BookmarkService {
	return BookmarkService{
		db:    db,
		redis: redis,
	}
}

func (b BookmarkService) BookmarkCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error) {
	if len(threadIds) == 0 {
        return make(map[string]bool), nil
    }

    idMap := make(map[string]bool, len(threadIds))
    key := fmt.Sprintf("user:%s:bookmarks", userId)

	threadIdsInterface := make([]interface{}, len(threadIds))
	for i, id := range threadIds {
		threadIdsInterface[i] = id
	}
	existsMap, err := b.redis.SMIsMember(ctx, key, threadIdsInterface...).Result()
    if err != nil {
        return nil, err
    }

    var missingFromRedis []string
    for i, exists := range existsMap {
        threadId := threadIds[i]
        if exists {
            idMap[threadId] = true
        } else {
            missingFromRedis = append(missingFromRedis, threadId)
            idMap[threadId] = false
        }
    }

    if len(missingFromRedis) == 0 {
        return idMap, nil
    }

    var bookmarks []model.Bookmark
    err = b.db.Where("user_id = ? AND thread_id IN (?)", userId, missingFromRedis).Find(&bookmarks).Error
    if err != nil {
        return nil, err
    }

    foundThreads := make(map[string]struct{}, len(bookmarks))
    for _, like := range bookmarks {
        idMap[like.ThreadId] = true
        foundThreads[like.ThreadId] = struct{}{}
    }

    if len(foundThreads) > 0 {
        var foundIds []interface{}
        for threadId := range foundThreads {
            foundIds = append(foundIds, threadId)
        }
        
        err = b.redis.SAdd(ctx, key, foundIds...).Err()
        if err != nil {
            return nil, err
        }
        b.redis.Expire(ctx, key, 20*time.Minute)
    }

    return idMap, nil
}

// BookmarkThread implements types.BookmarkService.
func (b BookmarkService) BookmarkThread(ctx context.Context, userId string, threadId string) (int64, error) {
	bookmark := model.Bookmark{
		UserId:   userId,
		ThreadId: threadId,
	}

	result := b.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "thread_id"}, {Name: "user_id"}},
		DoNothing: true,
	}).Create(&bookmark)
	
	if result.Error != nil {
		return -1, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, errors.New("conflict occurred: record already exists")
	}

	countKey := fmt.Sprintf("thread:%s:bookmark-count", threadId)
	newCount, err := b.redis.Incr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	userBookmarksKey := fmt.Sprintf("user:%s:bookmarks", userId)
	err = b.redis.SAdd(ctx, userBookmarksKey, threadId).Err()
	if err != nil {
		return -1, err 
	}
	err = b.redis.Expire(ctx, userBookmarksKey, 20*time.Minute).Err()
	if err != nil {
		return -1, err
	}

	return newCount, nil
}

// GetBookmarkCounts implements types.BookmarkService.
func (b BookmarkService) GetBookmarkCounts(ctx context.Context, threadIds []string) (map[string]int64, error) {
	if len(threadIds) == 0 {
		return make(map[string]int64), nil
	}

	idMap := make(map[string]int64, len(threadIds))
	cacheMissed := make([]string, 0, len(threadIds))

	pipe := b.redis.TxPipeline()
	cmds := make(map[string]*redis.StringCmd, len(threadIds))

	for _, id := range threadIds {
		key := fmt.Sprintf("thread:%s:bookmark-count", id)
		cmds[id] = pipe.Get(ctx, key)
	}

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, err
	}

	for id, cmd := range cmds {
		val, err := cmd.Result()
		if err == redis.Nil {
			cacheMissed = append(cacheMissed, id)
		} else if err != nil {
			return nil, err
		} else {
			count, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, err
			}
			idMap[id] = count
			zap.L().Sugar().Infof("cache hit post %s bookmarkcount %d", id, count)
		}
	}

	if len(cacheMissed) == 0 {
		return idMap, nil
	}

	var counts []struct {
		ThreadID string `gorm:"column:thread_id"`
		Count    int64  `gorm:"column:count"`
	}

	err := b.db.Model(&model.Bookmark{}).
        Select("thread_id, COUNT(*) as count").
        Where("thread_id IN (?)", cacheMissed).
        Group("thread_id").
        Scan(&counts).Error

	if err != nil {
		return nil, err
	}
    pipe = b.redis.TxPipeline()
    countMap := make(map[string]int64, len(counts))
    for _, result := range counts {
        countMap[result.ThreadID] = result.Count
        idMap[result.ThreadID] = result.Count
        key := fmt.Sprintf("thread:%s:bookmark-count", result.ThreadID)
        pipe.Set(ctx, key, result.Count, 20*time.Minute)
        zap.L().Sugar().Infof("cache miss post %s bookmarkcount %d", result.ThreadID, result.Count)
    }
    
    for _, id := range cacheMissed {
        if _, exists := countMap[id]; !exists {
            idMap[id] = 0
            key := fmt.Sprintf("thread:%s:bookmark-count", id)
            pipe.Set(ctx, key, 0, 20*time.Minute)
            zap.L().Sugar().Infof("cache miss post %s bookmarkcount 0", id)
        }
    }
    
    if _, err := pipe.Exec(ctx); err != nil {
        return nil, err
    }
	return idMap, nil
}

// GetUserBookmarks implements types.BookmarkService.
func (b BookmarkService) GetUserBookmarks(ctx context.Context, userId string) ([]string, error) {
	var bookmarks []model.Bookmark
	
	err := b.db.Where("user_id = ?", userId).Find(&bookmarks).Error
	if err != nil {
		return nil, err
	}

	threadIds := make([]string, len(bookmarks))
	for i, bookmark := range bookmarks {
		threadIds[i] = bookmark.ThreadId
	}

	return threadIds, nil
}

// UnbookmarkThread implements types.BookmarkService.
func (b BookmarkService) UnbookmarkThread(ctx context.Context, userId string, threadId string) (int64, error) {
	result := b.db.Where("user_id = ? AND thread_id = ?", userId, threadId).Delete(&model.Bookmark{})
	if result.Error != nil {
		return -1, result.Error
	}

	if result.RowsAffected == 0 {
		return -1, nil 
	}

	countKey := fmt.Sprintf("thread:%s:bookmark-count", threadId)
	newCount, err := b.redis.Decr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	if newCount < 0 {
		_ = b.redis.Set(ctx, countKey, 0, 0).Err()
	}

	userBookmarksKey := fmt.Sprintf("user:%s:bookmarks", userId)
	err = b.redis.SRem(ctx, userBookmarksKey, threadId).Err()
	if err != nil {
		return -1, err
	}

	return newCount, nil
}

