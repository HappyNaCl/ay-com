package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/community/handler/community"
	"github.com/HappyNaCl/tpa-web/backend/services/community/service"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)


type CommunityGrpcServer struct {
	addr string
}

func NewCommunityGrpcServer(addr string) *CommunityGrpcServer {
	return &CommunityGrpcServer{
		addr: addr,
	}
}

func (s *CommunityGrpcServer) Run(db *gorm.DB) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	communityService := service.NewCommunityService(db)
	handler.NewCommunityGrpcHandler(grpcServer, communityService)

	log.Println("[INFO] Community gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}