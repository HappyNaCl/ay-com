package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

type RepostService struct {
	db *gorm.DB;
	redis *redis.Client;
    rabbitCh *amqp.Channel
}

func NewRepostService(db *gorm.DB, redis *redis.Client, rabbitCh *amqp.Channel) types.RepostService {
	return &RepostService{
		db: db,
		redis: redis,
        rabbitCh: rabbitCh,
	}
}

func (r *RepostService) RepostCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error) {
    if len(threadIds) == 0 {
        return make(map[string]bool), nil
    }

    idMap := make(map[string]bool, len(threadIds))
    key := fmt.Sprintf("user:%s:reposts", userId)

	threadIdsInterface := make([]interface{}, len(threadIds))
	for i, id := range threadIds {
		threadIdsInterface[i] = id
	}
	existsMap, err := r.redis.SMIsMember(ctx, key, threadIdsInterface...).Result()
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

    var reposts []model.Repost
    err = r.db.Where("user_id = ? AND thread_id IN (?)", userId, missingFromRedis).Find(&reposts).Error
    if err != nil {
        return nil, err
    }

    foundThreads := make(map[string]struct{}, len(reposts))
    for _, repost := range reposts {
        idMap[repost.ThreadId] = true
        foundThreads[repost.ThreadId] = struct{}{}
    }

    if len(foundThreads) > 0 {
        var foundIds []interface{}
        for threadId := range foundThreads {
            foundIds = append(foundIds, threadId)
        }
        
        err = r.redis.SAdd(ctx, key, foundIds...).Err()
        if err != nil {
            return nil, err
        }
        r.redis.Expire(ctx, key, 20*time.Minute)
    }

    return idMap, nil
}

func (r *RepostService) GetUserReposts(ctx context.Context, threadId string) ([]string, error) {
	panic("unimplemented")
}

func (r *RepostService) GetRepostCounts(ctx context.Context, threadIds []string) (map[string]int64, error) {
    if len(threadIds) == 0 {
        return make(map[string]int64), nil
    }

    idMap := make(map[string]int64, len(threadIds))
    cacheMissed := make([]string, 0, len(threadIds))
    
    pipe := r.redis.TxPipeline()
    cmds := make(map[string]*redis.StringCmd, len(threadIds))
    
    for _, id := range threadIds {
        key := fmt.Sprintf("thread:%s:repost-count", id)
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
            zap.L().Sugar().Infof("cache hit post %s repostcount %d", id, count)
        }
    }
    
    if len(cacheMissed) == 0 {
        return idMap, nil
    }
    
    var counts []struct {
        ThreadID string `gorm:"column:thread_id"`
        Count    int64  `gorm:"column:count"`
    }
    
    err := r.db.Model(&model.Repost{}).
        Select("thread_id, COUNT(*) as count").
        Where("thread_id IN (?)", cacheMissed).
        Group("thread_id").
        Scan(&counts).Error
    
    if err != nil {
        return nil, err
    }
    
    pipe = r.redis.TxPipeline()
    countMap := make(map[string]int64, len(counts))
    for _, result := range counts {
        countMap[result.ThreadID] = result.Count
        idMap[result.ThreadID] = result.Count
        key := fmt.Sprintf("thread:%s:repost-count", result.ThreadID)
        pipe.Set(ctx, key, result.Count, 20*time.Minute)
        zap.L().Sugar().Infof("cache miss post %s repostcount %d", result.ThreadID, result.Count)
    }
    
    for _, id := range cacheMissed {
        if _, exists := countMap[id]; !exists {
            idMap[id] = 0
            key := fmt.Sprintf("thread:%s:repost-count", id)
            pipe.Set(ctx, key, 0, 20*time.Minute)
            zap.L().Sugar().Infof("cache miss post %s repostcount 0", id)
        }
    }
    
    if _, err := pipe.Exec(ctx); err != nil {
        return nil, err
    }
    
    return idMap, nil
}

func (r *RepostService) RepostThread(ctx context.Context, userId string, threadId string) (int64, error) {
	repost := model.Repost{
		UserId:   userId,
		ThreadId: threadId,
	}
    
    result := r.db.Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "thread_id"}, {Name: "user_id"}},
        DoNothing: true,
    }).Create(&repost)
    
    if result.Error != nil {
        return -1, result.Error
    }
    if result.RowsAffected == 0 {
        return 0, errors.New("conflict occurred: record already exists")
    }

	countKey := fmt.Sprintf("thread:%s:repost-count", threadId)
	newCount, err := r.redis.Incr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	userRepostsKey := fmt.Sprintf("user:%s:reposts", userId)
	err = r.redis.SAdd(ctx, userRepostsKey, threadId).Err()
	if err != nil {
		return -1, err 
	}
	err = r.redis.Expire(ctx, userRepostsKey, 20*time.Minute).Err()
	if err != nil {
		return -1, err
	}

    notification := types.ThreadNotification{
        ThreadId: threadId,
        ActorId: userId,
        Type: types.RepostNotification,
    }

    jsonMessage, err := json.Marshal(notification)
    if err != nil {
        return -1, err
    }

    r.rabbitCh.Publish(
        "",
        "thread_reposted",
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        []byte(jsonMessage),
        },
    )

	return newCount, nil
}

func (r *RepostService) UnrepostThread(ctx context.Context, userId string, threadId string) (int64, error) {
	result := r.db.Where("user_id = ? AND thread_id = ?", userId, threadId).Delete(&model.Repost{})
	if result.Error != nil {
		return -1, result.Error
	}

	if result.RowsAffected == 0 {
		return -1, nil 
	}

	countKey := fmt.Sprintf("thread:%s:repost-count", threadId)
	newCount, err := r.redis.Decr(ctx, countKey).Result()
	if err != nil {
		return -1, err
	}

	if newCount < 0 {
		_ = r.redis.Set(ctx, countKey, 0, 0).Err()
	}

	userRepostsKey := fmt.Sprintf("user:%s:reposts", userId)
	err = r.redis.SRem(ctx, userRepostsKey, threadId).Err()
	if err != nil {
		return -1, err
	}

	return newCount, nil
}