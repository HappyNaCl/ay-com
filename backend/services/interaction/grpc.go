package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/interaction/handler/interaction"
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/service"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)
type InteractionGrpcHandler struct {
	addr string
}

func NewInteractionGrpcHandler(addr string) *InteractionGrpcHandler {
	return &InteractionGrpcHandler{
		addr: addr,
	}
}

func (s *InteractionGrpcHandler) Run(db *gorm.DB, redis *redis.Client, rabbitCh *amqp.Channel) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	likeService := service.NewLikeService(db, redis, rabbitCh)
	bookmarkService := service.NewBookmarkService(db, redis)
	repostService := service.NewRepostService(db, redis, rabbitCh)
	handler.NewInteractionGrpcHandler(grpcServer, likeService, bookmarkService, repostService)

	log.Println("[INFO] Interaction gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}