package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/message"
	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
	"github.com/HappyNaCl/tpa-web/backend/services/message/types"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MessageGrpcHandler struct {
	chatService types.ChatService
	chatroomService types.ChatroomService
	chatmediaService types.ChatMediaService

	message.UnimplementedMessageServiceServer
}

type RequestPayload struct {
	Text string `json:"text,omitempty"`
}

type ResponsePayload struct {
	Prediction int `json:"prediction"`
}

func NewMessageGrpcHandler(grpc *grpc.Server, chatService types.ChatService, chatroomService types.ChatroomService, chatmediaService types.ChatMediaService) {
	grpcHandler := &MessageGrpcHandler{
		chatService: chatService,
		chatroomService: chatroomService,
		chatmediaService: chatmediaService,
	}

	message.RegisterMessageServiceServer(grpc, grpcHandler)
}

func (m *MessageGrpcHandler) CreatePrivateChatroom(ctx context.Context, req *message.CreatePrivateChatroomRequest) (*message.CreatePrivateChatroomResponse, error) {
	chatroom, err := m.chatroomService.CreatePrivateChatroom(ctx, req.Username, req.Participant)
	if err != nil {
		return nil, err
	}

	return &message.CreatePrivateChatroomResponse{
		Chatroom: &message.Chatroom{
			Id: chatroom.Id.String(),
			IsPrivate: chatroom.IsPrivate,
		},
	}, nil
}

func (m *MessageGrpcHandler) CreateChatroom(ctx context.Context, req *message.CreateChatroomRequest) (*message.CreateChatroomResponse, error) {
	chatroom, err := m.chatroomService.CreateChatroom(ctx, req.Name, req.ParticipantUsername)
	if err != nil {
		return nil, err
	}

	return &message.CreateChatroomResponse{
		Chatroom: &message.Chatroom{
			Id: chatroom.Id.String(),
			Name: chatroom.Name,
			IsPrivate: chatroom.IsPrivate,
		},
	}, nil
}

func (m *MessageGrpcHandler) GetChatroomByUser(ctx context.Context, req *message.GetChatroomByUserRequest) (*message.GetChatroomByUserResponse, error) {
	chatrooms, err := m.chatroomService.GetChatroomsByUser(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	var chatroomList []*message.Chatroom
	for _, chatroom := range chatrooms {
		chatroomParticipants := make([]*message.Participants, 0)
		for _, participants := range chatroom.Participants {
			chatroomParticipants = append(chatroomParticipants, &message.Participants{
				ChatroomId: chatroom.Id.String(),
				Username: participants.Username,
			})
		}

		chatroomList = append(chatroomList, &message.Chatroom{
			Id: chatroom.Id.String(),
			Name: chatroom.Name,
			Participants: chatroomParticipants,
			IsPrivate: chatroom.IsPrivate,
		})
	}

	zap.L().Sugar().Infof("%v", chatroomList)
	return &message.GetChatroomByUserResponse{
		Chatrooms: chatroomList,
	}, nil
}

func (m *MessageGrpcHandler) GetChatByChatroom(ctx context.Context, req *message.GetChatByChatroomRequest) (*message.GetChatByChatroomResponse, error) {
	if req.ChatroomId == "" {
		return nil, errors.New("chatroomId is required")
	}

	if req.Username == "" {
		return nil, errors.New("username is required")
	}
	
	chatroom, err := m.chatroomService.GetChatroomById(ctx, req.Username, req.ChatroomId)
	if err != nil {
		return nil, err
	}

	chatList := make([]*message.Chat, 0)
	for _, chat := range chatroom.Chats {
		chatList = append(chatList, &message.Chat{
			Id: chat.Id.String(),
			ChatroomId: chat.ChatroomId.String(),
			Username: chat.Username,
			Content: chat.Content,
			CreatedAt: chat.CreatedAt.Unix(),
		})
	}

	return &message.GetChatByChatroomResponse{
		Chatroom: &message.Chatroom{
			Id: chatroom.Id.String(),
			Name: chatroom.Name,
			Chats: chatList,
			IsPrivate: chatroom.IsPrivate,
		},
	}, nil
}

func (m *MessageGrpcHandler) CreateChat(ctx context.Context, req *message.CreateChatRequest) (*message.CreateChatResponse, error) {
	if req.Chat.Username == "" {
		return nil, errors.New("username is required")
	}
	
	requestPayload := &RequestPayload{
		Text: req.Chat.Content,
	}

	zap.L().Sugar().Infof("AI request payload: %s", requestPayload.Text)

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to marshal ai request payload: %v", err)
	}

	aiReq, err := http.NewRequest("POST", os.Getenv("AI_SERVICE_URL"), strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create ai request: %v", err)
	}

	aiReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(aiReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to send ai request: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to read ai response: %v", err)
	}

	var responsePayload ResponsePayload
	err = json.Unmarshal(body, &responsePayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal ai response: %v", err)
	}

	if responsePayload.Prediction == 1 { 
		return nil, status.Errorf(codes.InvalidArgument, "content is not allowed")
	}
	zap.L().Sugar().Infof("AI response payload: %v", responsePayload)
	zap.L().Sugar().Infof("AI response: %s", responsePayload.Prediction)
	
	resp.Body.Close()
	
	chatId, err := m.chatService.CreateChat(ctx, &model.Chat{
		ChatroomId: uuid.MustParse(req.Chat.ChatroomId),
		Username: req.Chat.Username,
		Content: req.Chat.Content,
		CreatedAt: time.Unix(req.Chat.CreatedAt, 0),
	})
	if err != nil {
		return nil, err
	}

	return &message.CreateChatResponse{
		ChatId: chatId,
	}, nil
}

func (m *MessageGrpcHandler) DeleteChatHistory(ctx context.Context, req *message.DeleteChatHistoryRequest) (*message.DeleteChatHistoryResponse, error) {
	err := m.chatroomService.DeleteChatHistory(ctx, req.ChatroomId, req.Username)
	if err != nil {
		return nil, err
	}

	return &message.DeleteChatHistoryResponse{
		Success: true,
	}, nil
}

func (m *MessageGrpcHandler) UpdateChatHistory(ctx context.Context, req *message.UpdateChatHistoryRequest) (*message.UpdateChatHistoryResponse, error) {
	err := m.chatroomService.UpdateChatHistory(ctx, req.ChatroomId, req.Username)
	if err != nil {
		return nil, err
	}

	return &message.UpdateChatHistoryResponse{
		Success: true,
	}, nil
}

func (m *MessageGrpcHandler) SearchChatroom(ctx context.Context, req *message.SearchChatroomRequest) (*message.SearchChatroomResponse, error) {
	chatrooms, err := m.chatroomService.SearchChatroom(ctx, req.Query)
	if err != nil {
		return nil, err
	}

	var chatroomList []*message.Chatroom
	for _, chatroom := range chatrooms {
		chatroomList = append(chatroomList, &message.Chatroom{
			Id: chatroom.Id.String(),
			Name: chatroom.Name,
			IsPrivate: chatroom.IsPrivate,
		})
	}

	return &message.SearchChatroomResponse{
		Chatrooms: chatroomList,
	}, nil
}