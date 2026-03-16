package main

import (
	"log"
	"net"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	handler "github.com/HappyNaCl/tpa-web/backend/services/message/handler/message"
	"github.com/HappyNaCl/tpa-web/backend/services/message/service"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type MessageGrpcServer struct {
	addr string
}

func NewMessageGrpcServer(addr string) *MessageGrpcServer {
	return &MessageGrpcServer{
		addr: addr,
	}
}

func (s *MessageGrpcServer) Run(db *gorm.DB, redis *redis.Client, sc *grpc.ClientConn) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	chatService := service.NewChatService(db, redis)
	chatroomService := service.NewChatroomService(db, redis)

	supabaseClient := supabase.NewSupabaseServiceClient(sc)
	chatMediaService := service.NewChatMediaService(supabaseClient, db)
	handler.NewMessageGrpcHandler(grpcServer, chatService, chatroomService, chatMediaService)

	log.Println("[INFO] Message gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}