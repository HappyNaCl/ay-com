package service

import (
	"context"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/types"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TagService struct {
	db    *gorm.DB
	redis *redis.Client
}

func (t *TagService) GetTopTags(ctx context.Context, n int) ([]*model.TopTags, error) {
	const redisKey = "top_tags"	
	var tags []*model.TopTags
	zs, err := t.redis.ZRevRangeWithScores(ctx, redisKey, 0, int64(n-1)).Result()
	if err == nil && len(zs) > 0 {
		for _, z := range zs {
			tags = append(tags, &model.TopTags{
				Tag: z.Member.(string),
				Count: int(z.Score),
			})
		}

		if len(tags) == n {
			return tags, nil
		}
	}

	var tagsFromDB []*model.TopTags
	err = t.db.Raw(`
		SELECT tags.id, tags.tag, COUNT(thread_tags.thread_id) AS count
		FROM tags
		JOIN thread_tags ON tags.id = thread_tags.tag_id
		GROUP BY tags.id
		ORDER BY count DESC
		LIMIT ?
	`, n).Scan(&tagsFromDB).Error

	if err != nil {
		return nil, err
	}

	if len(tagsFromDB) > 0 {
		z := make([]redis.Z, len(tagsFromDB))
		for i, tag := range tagsFromDB {
			z[i] = redis.Z{
				Score:  float64(tag.Count),
				Member: tag.Tag,
			}
		}
		_ = t.redis.ZAdd(ctx, redisKey, z...).Err()
		_ = t.redis.Expire(ctx, redisKey, 10*time.Minute).Err()
	}


	return tags, nil
}

func NewTagService(db *gorm.DB, redis *redis.Client) types.TagService {
	return &TagService{
		db:    db,
		redis: redis,
	}
}
