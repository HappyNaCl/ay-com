package service

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
	"github.com/HappyNaCl/tpa-web/backend/services/message/types"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ChatroomService struct {
	db    *gorm.DB
	redis *redis.Client
}

// SearchChatroom implements types.ChatroomService.
func (c *ChatroomService) SearchChatroom(ctx context.Context, query string) ([]*model.Chatroom, error) {
	var chatroomIds []string
	err := c.db.
	  Model(&model.Chat{}).
	  Distinct().
	  Select("chatroom_id").
	  Where("content LIKE ?", "%"+query+"%").
	  Find(&chatroomIds).Error

	if err != nil {
		return nil, err
	}

	var chatrooms []*model.Chatroom
	err = c.db.Where("id IN ?", chatroomIds).Preload("Participants").Preload("Chats").Preload("Chats.Medias").Find(&chatrooms).Error
	if err != nil {
		return nil, err
	}

	zap.L().Sugar().Infof("chatroomIds: %v, query: %s", chatroomIds, query)
	zap.L().Sugar().Infof("%v %d", chatrooms, len(chatrooms))
	return chatrooms, nil
}

func (c *ChatroomService) CreateChatroom(ctx context.Context, name string, participants []string) (*model.Chatroom, error) {
	chatroom := &model.Chatroom{
		Name: name,
	}

	err := c.db.Create(chatroom).Error
	if err != nil {
		return nil, err
	}

	for _, participant := range participants {
		p := model.Participant{
			ChatroomId: chatroom.Id,
			Username:   participant,
		}
		err = c.db.Create(&p).Error
		if err != nil {
			return nil, err
		}

		history := model.ChatHistory{
			Username:   participant,
			ChatroomId: chatroom.Id,
			IsShown:    true,
		}

		err = c.db.Create(&history).Error
		if err != nil {
			return nil, err
		}
	}

	return chatroom, nil
}

func (c *ChatroomService) GetChatroomsByUser(ctx context.Context, username string) ([]*model.Chatroom, error) {
	var history []model.ChatHistory
	err := c.db.Where("username = ? AND is_shown = true", username).Find(&history).Error
	if err != nil {
		return nil, err
	}

	chatroomIds := make([]string, 0, len(history))
	for _, h := range history {
		chatroomIds = append(chatroomIds, h.ChatroomId.String())
	}
	zap.L().Sugar().Infof("chatroomIds: %v, username: %s", chatroomIds, username)
	var chatrooms []*model.Chatroom
	err = c.db.Where("id IN ?", chatroomIds).Preload("Participants").Preload("Chats").Preload("Chats.Medias").Find(&chatrooms).Error
	if err != nil {
		return nil, err
	}

	zap.L().Sugar().Infof("%d", len(chatrooms))
	return chatrooms, nil
}

func (c *ChatroomService) GetChatroomById(ctx context.Context, username, chatroomId string) (*model.Chatroom, error) {
	history := &model.ChatHistory{
		ChatroomId: uuid.MustParse(chatroomId),
		Username:   username,
		IsShown:    true,
	}

	err := c.db.Where("chatroom_id = ? AND username = ?", chatroomId, username).FirstOrCreate(history).Error
	if err != nil {
		return nil, err
	}
	zap.L().Sugar().Info(history)


	chatroom := &model.Chatroom{}
	err = c.db.Where("id = ?", chatroomId).Preload("Participants").Preload("Chats").Preload("Chats.Medias").First(chatroom).Error
	if err != nil {
		return nil, err
	}

	return chatroom, nil
}

func (c *ChatroomService) AddParticipant(ctx context.Context, chatroomId string, username string) error {
	chatroom := &model.Chatroom{}
	err := c.db.Where("id = ?", chatroomId).First(chatroom).Error
	if err != nil {
		return err
	}

	participant := model.Participant{
		ChatroomId: chatroom.Id,
		Username:   username,
	}

	err = c.db.Create(&participant).Error
	if err != nil {
		return err
	}

	history := model.ChatHistory{
		Username:   username,
		ChatroomId: chatroom.Id,
		IsShown:    true,
	}
	err = c.db.Create(&history).Error
	if err != nil {
		return err
	}

	return nil
}

func (c *ChatroomService) DeleteParticipant(ctx context.Context, chatroomId string, username string) error {
	chatroom := &model.Chatroom{}
	err := c.db.Where("id = ?", chatroomId).First(chatroom).Error
	if err != nil {
		return err
	}

	participant := model.Participant{
		ChatroomId: chatroom.Id,
		Username:   username,
	}

	err = c.db.Delete(&participant).Error
	if err != nil {
		return err
	}

	err = c.db.Where("username = ? AND chatroom_id = ?", username, chatroom.Id).Delete(&model.ChatHistory{}).Error
	if err != nil {
		return err
	}

	return nil
}

func NewChatroomService(db *gorm.DB, redis *redis.Client) types.ChatroomService {
	return &ChatroomService{
		db:    db,
		redis: redis,
	}
}

func (c *ChatroomService) CreatePrivateChatroom(ctx context.Context, username, participant string) (*model.Chatroom, error) {
	var chatroom model.Chatroom
	err := c.db.Raw(`
		SELECT c.* FROM chatrooms c
		JOIN participants p ON c.id = p.chatroom_id
		WHERE c.is_private = true AND p.username IN (?, ?)
		GROUP BY c.id
		HAVING COUNT(*) = 2
		LIMIT 1
	`, username, participant).Scan(&chatroom).Error

	if err != nil {
		return nil, err
	}

	if chatroom.Id != uuid.Nil {
		// chatroom found, ensure history exists
		history := model.ChatHistory{
			Username:   username,
			ChatroomId: chatroom.Id,
			IsShown:    true,
		}
		err = c.db.Where("username = ? AND chatroom_id = ?", username, chatroom.Id).FirstOrCreate(&history).Error
		if err != nil {
			return nil, err
		}
		return &chatroom, nil
	}

	// chatroom not found, create new
	newChatroom := &model.Chatroom{IsPrivate: true}
	err = c.db.Create(newChatroom).Error
	if err != nil {
		return nil, err
	}

	participants := []model.Participant{
		{ChatroomId: newChatroom.Id, Username: username},
		{ChatroomId: newChatroom.Id, Username: participant},
	}
	err = c.db.Create(&participants).Error
	if err != nil {
		return nil, err
	}

	for _, p := range participants {
		history := model.ChatHistory{
			Username:   p.Username,
			ChatroomId: newChatroom.Id,
			IsShown:    true,
		}
		err = c.db.Create(&history).Error
		if err != nil {
			return nil, err
		}
	}

	newChatroom.Participants = participants
	return newChatroom, nil
}

func (c *ChatroomService) DeleteChatHistory(ctx context.Context, chatroomId string, username string) error {
	err := c.db.Model(&model.ChatHistory{}).
			Where("chatroom_id = ? AND username = ?", chatroomId, username).
			Updates(map[string]interface{}{
			"is_shown": false,
			}).Error

	if err != nil {
		return err
	}

	return nil
}

func (c *ChatroomService) UpdateChatHistory(ctx context.Context, chatroomId string, username string) error {
	chatHistory := &model.ChatHistory{
		ChatroomId: uuid.MustParse(chatroomId),
		Username:   username,
		IsShown:    true,
	}

	err := c.db.Where("chatroom_id = ? AND username = ?", chatroomId, username).Updates(chatHistory).Error
	if err != nil {
		return err
	}

	return nil
}
