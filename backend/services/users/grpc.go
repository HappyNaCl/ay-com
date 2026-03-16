package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/users/handler/users"
	"github.com/HappyNaCl/tpa-web/backend/services/users/service"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type UserGRPCServer struct {
	addr string 
}

func NewUserGRPCServer(addr string) *UserGRPCServer {
	return &UserGRPCServer{
		addr: addr,
	}
}

func (s *UserGRPCServer) Run(db *gorm.DB, redis *redis.Client, sc *grpc.ClientConn) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	userService := service.NewUserService(db, redis, sc)
	handler.NewGrpcUserService(grpcServer, userService)

	log.Println("[INFO] User gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}