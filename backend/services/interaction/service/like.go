package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/interaction/model"
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LikeService struct {
	db          *gorm.DB
	redisClient *redis.Client
    rabbitCh 	  *amqp.Channel
}

func NewLikeService(db *gorm.DB, redis *redis.Client, rabbitCh *amqp.Channel) types.LikeService {
	return &LikeService{
		db:          db,
		redisClient: redis,
        rabbitCh:    rabbitCh,
	}
}

func (l *LikeService) GetLikeCounts(ctx context.Context, threadIds []string) (map[string]int64, error) {
    if len(threadIds) == 0 {
        return make(map[string]int64), nil
    }

    idMap := make(map[string]int64, len(threadIds))
    cacheMissed := make([]string, 0, len(threadIds))
    
    pipe := l.redisClient.TxPipeline()
    cmds := make(map[string]*redis.StringCmd, len(threadIds))
    
    for _, id := range threadIds {
        key := fmt.Sprintf("thread:%s:like-count", id)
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
            zap.L().Sugar().Infof("cache hit post %s likecount %d", id, count)
        }
    }
    
    if len(cacheMissed) == 0 {
        return idMap, nil
    }
    
    var counts []struct {
        ThreadID string `gorm:"column:thread_id"`
        Count    int64  `gorm:"column:count"`
    }
    
    err := l.db.Model(&model.Like{}).
        Select("thread_id, COUNT(*) as count").
        Where("thread_id IN (?)", cacheMissed).
        Group("thread_id").
        Scan(&counts).Error
    
    if err != nil {
        return nil, err
    }
    
    pipe = l.redisClient.TxPipeline()
    countMap := make(map[string]int64, len(counts))
    for _, result := range counts {
        countMap[result.ThreadID] = result.Count
        idMap[result.ThreadID] = result.Count
        key := fmt.Sprintf("thread:%s:like-count", result.ThreadID)
        pipe.Set(ctx, key, result.Count, 20*time.Minute)
        zap.L().Sugar().Infof("cache miss post %s likecount %d", result.ThreadID, result.Count)
    }
    
    for _, id := range cacheMissed {
        if _, exists := countMap[id]; !exists {
            idMap[id] = 0
            key := fmt.Sprintf("thread:%s:like-count", id)
            pipe.Set(ctx, key, 0, 20*time.Minute)
            zap.L().Sugar().Infof("cache miss post %s likecount 0", id)
        }
    }
    
    if _, err := pipe.Exec(ctx); err != nil {
        return nil, err
    }
    
    return idMap, nil
}


// GetUserLikes implements types.LikeService.
func (l *LikeService) GetUserLikes(ctx context.Context, userId string) ([]string, error) {
    var likes []model.Like
    err := l.db.Where("user_id = ?", userId).Order("created_at DESC").Find(&likes).Error
    if err != nil {
        return nil, err
    }

    threadIds := make([]string, len(likes))
    for i, like := range likes {
        threadIds[i] = like.ThreadId
    }

    return threadIds, nil
}

func (l *LikeService) LikeCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error) {
    if len(threadIds) == 0 {
        return make(map[string]bool), nil
    }

    idMap := make(map[string]bool, len(threadIds))
    key := fmt.Sprintf("user:%s:likes", userId)

	threadIdsInterface := make([]interface{}, len(threadIds))
	for i, id := range threadIds {
		threadIdsInterface[i] = id
	}
	existsMap, err := l.redisClient.SMIsMember(ctx, key, threadIdsInterface...).Result()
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

    var likes []model.Like
    err = l.db.Where("user_id = ? AND thread_id IN (?)", userId, missingFromRedis).Find(&likes).Error
    if err != nil {
        return nil, err
    }

    foundThreads := make(map[string]struct{}, len(likes))
    for _, like := range likes {
        idMap[like.ThreadId] = true
        foundThreads[like.ThreadId] = struct{}{}
    }

    if len(foundThreads) > 0 {
        var foundIds []interface{}
        for threadId := range foundThreads {
            foundIds = append(foundIds, threadId)
        }
        
        err = l.redisClient.SAdd(ctx, key, foundIds...).Err()
        if err != nil {
            return nil, err
        }
        l.redisClient.Expire(ctx, key, 20*time.Minute)
    }

    return idMap, nil
}

// LikeThread implements types.LikeService.
func (l *LikeService) LikeThread(ctx context.Context, userId string, threadId string) (int64, error) {
	like := model.Like{
		UserId:   userId,
		ThreadId: threadId,
	}

    result := l.db.Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "thread_id"}, {Name: "user_id"}},
        DoNothing: true,
    }).Create(&like)
    
    if result.Error != nil {
        return -1, result.Error
    }
    if result.RowsAffected == 0 {
        return 0, errors.New("conflict occurred: record already exists")
    }

	countKey := fmt.Sprintf("thread:%s:like-count", threadId)
	newCount, err := l.redisClient.Incr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	userLikesKey := fmt.Sprintf("user:%s:likes", userId)
	err = l.redisClient.SAdd(ctx, userLikesKey, threadId).Err()
	if err != nil {
		return -1, err 
	}
	err = l.redisClient.Expire(ctx, userLikesKey, 20*time.Minute).Err()
	if err != nil {
		return -1, err
	}

    notification := types.ThreadNotification{
        ThreadId: threadId,
        ActorId: userId,
        Type: types.LikeNotification,
    }

    jsonMessage, err := json.Marshal(notification)
    if err != nil {
        return -1, err
    }

    l.rabbitCh.Publish(
        "",
        "thread_liked",
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        []byte(jsonMessage),
        },
    )

	return newCount, nil
}

func (l *LikeService) UnlikeThread(ctx context.Context, userId string, threadId string) (int64, error) {
	result := l.db.Where("user_id = ? AND thread_id = ?", userId, threadId).Delete(&model.Like{})
	if result.Error != nil {
		return -1, result.Error
	}

	if result.RowsAffected == 0 {
		return -1, nil 
	}

	countKey := fmt.Sprintf("thread:%s:like-count", threadId)
	newCount, err := l.redisClient.Decr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	if newCount < 0 {
		_ = l.redisClient.Set(ctx, countKey, 0, 0).Err()
	}

	userLikesKey := fmt.Sprintf("user:%s:likes", userId)
	err = l.redisClient.SRem(ctx, userLikesKey, threadId).Err()
	if err != nil {
		return -1, err
	}

	return newCount, nil
}

func (l *LikeService) GetSortedLike(ctx context.Context, threadIds []string) ([]string, error) {
	if len(threadIds) == 0 {
		return nil, nil
	}

	type result struct {
		ThreadId  string
		LikeCount int
	}

	var results []result

	err := l.db.WithContext(ctx).
		Model(&model.Like{}).
		Select("thread_id, COUNT(*) as like_count").
		Where("thread_id IN ?", threadIds).
		Group("thread_id").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// Build map of threadId -> likeCount
	likeCountMap := make(map[string]int)
	for _, r := range results {
		likeCountMap[r.ThreadId] = r.LikeCount
	}

	sort.Slice(threadIds, func(i, j int) bool {
		return likeCountMap[threadIds[i]] > likeCountMap[threadIds[j]]
	})

	return threadIds, nil
}