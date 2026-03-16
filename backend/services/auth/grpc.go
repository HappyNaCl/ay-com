package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/auth/handler/auth"
	"github.com/HappyNaCl/tpa-web/backend/services/auth/service"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type AuthGrpcServer struct {
	addr string
}

func NewAuthGrpcServer(addr string) *AuthGrpcServer {
	return &AuthGrpcServer{
		addr: addr,
	}
}

func (s *AuthGrpcServer) Run(db *gorm.DB, redis *redis.Client, uc *grpc.ClientConn, sc *grpc.ClientConn, rabbitCh *amqp.Channel) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	authService := service.NewAuthService(db, redis, uc, sc, rabbitCh)
	otpService := service.NewOTPService(redis, rabbitCh)
	questionService := service.NewQuestionService(db, redis)
	handler.NewAuthGrpcHandler(grpcServer, authService, questionService, otpService)

	log.Println("[INFO] Auth gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}