package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"github.com/HappyNaCl/tpa-web/backend/services/auth/types"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type QuestionService struct {
	db *gorm.DB
	redis *redis.Client
}

func NewQuestionService(db *gorm.DB, redis *redis.Client) types.QuestionService{
	return &QuestionService{
		db, redis,
	}
}

func (qs *QuestionService) GetQuestion(ctx context.Context, req *auth.QuestionRequest) ([]*auth.Question, error) {
	var questions []*auth.Question

	data, err := qs.redis.Get(ctx, "questions").Bytes()
	if err == redis.Nil {
		zap.L().Sugar().Infof("Questions cache miss")
		res := qs.db.WithContext(ctx).Find(&questions)
		if res.Error != nil {
			return nil, res.Error
		}

		jsonData, err := json.Marshal(questions)
		if err != nil {
			return nil, err
		}

		err = qs.redis.Set(ctx, "questions", jsonData, 0).Err()
		if err != nil {
			return nil, err
		}

		return questions, nil
	} else if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &questions)
	if err != nil {
		return nil, err
	}

	zap.L().Sugar().Infof("Questions cache hit")
	return questions, nil
}


func (qs *QuestionService) GetQuestionByEmail(ctx context.Context, email string) (*model.Question, error){
	var user model.UserCredential

	result := qs.db.WithContext(ctx).
		Preload("Question").
		Where("email = ?", email).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return &model.Question{}, ErrUserNotFound
	}
	if result.Error != nil {
		return &model.Question{}, result.Error
	}

	return user.Question, nil
}