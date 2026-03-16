package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/thread/handler/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/service"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)


type ThreadGRPCServer struct {
	addr string
}

func NewThreadGRPCServer(addr string) *ThreadGRPCServer {
	return &ThreadGRPCServer{
		addr: addr,
	}
}

func (s *ThreadGRPCServer) Run(db *gorm.DB, redis *redis.Client, sc *grpc.ClientConn) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	threadService := service.NewThreadService(db, redis)
	mediaService := service.NewThreadMediaService(sc, db)
	categoryService := service.NewThreadCategoryService(db, redis)
	tagService := service.NewTagService(db, redis)
	handler.NewThreadGrpcHandler(grpcServer, threadService, mediaService, categoryService, tagService)

	log.Println("[INFO] Thread gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}