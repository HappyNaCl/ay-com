package service

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
	"github.com/HappyNaCl/tpa-web/backend/services/message/types"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ChatService struct {
	db    *gorm.DB
	redis *redis.Client
}


func (c *ChatService) GetChatByChatroomID(ctx context.Context, chatroomID string) ([]*model.Chat, error) {
	var chats []*model.Chat
	err := c.db.Where("chatroom_id = ?", chatroomID).First(chats).Error
	if err != nil {
		return nil, err
	}
	return chats, nil
}

func (c *ChatService) CreateChat(ctx context.Context, chat *model.Chat) (string, error) {
	err := c.db.Create(chat).Error
	if err != nil {
		return "", err
	}
	return chat.Id.String(), nil
}

// DeleteChat implements types.ChatService.
func (c *ChatService) DeleteChat(ctx context.Context, chatID string) error {
	panic("unimplemented")
}


func NewChatService(db *gorm.DB, redis *redis.Client) types.ChatService {
	return &ChatService{
		db:    db,
		redis: redis,
	}
}
