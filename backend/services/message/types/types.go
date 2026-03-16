package types

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/message"
	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
)

type ChatroomService interface {
	GetChatroomsByUser(ctx context.Context, userId string) ([]*model.Chatroom, error)
	CreateChatroom(ctx context.Context, name string, participants []string) (*model.Chatroom, error)
	CreatePrivateChatroom(ctx context.Context, username, participant string) (*model.Chatroom, error)
	AddParticipant(ctx context.Context, chatroomID string, userID string) error
	DeleteParticipant(ctx context.Context, chatroomID string, userID string) error
	GetChatroomById(ctx context.Context, username, chatroomId string) (*model.Chatroom, error)
	DeleteChatHistory(ctx context.Context, chatroomId string, username string) error 
	UpdateChatHistory(ctx context.Context, chatroomId string, username string) error
	SearchChatroom(ctx context.Context, query string) ([]*model.Chatroom, error)
}

type ChatService interface {
	CreateChat(ctx context.Context, chat *model.Chat) (string, error)
	DeleteChat(ctx context.Context, chatID string) error	
	GetChatByChatroomID(ctx context.Context, chatroomID string) ([]*model.Chat, error)
}

type ChatMediaService interface {
	UploadChatMedia(ctx context.Context, chatId string, medias []*message.ChatMedia) ([]*model.ChatMedia, error)
}