package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/notif/handler/notification"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type NotificationGrpcHandler struct {
	addr string
}

func NewNotificationGrpcHandler(addr string) *NotificationGrpcHandler {
	return &NotificationGrpcHandler{
		addr: addr,
	}
}

func (s *NotificationGrpcHandler) Run(db *gorm.DB, redis *redis.Client) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	handler.NewNotificationGrpcHandler(grpcServer, db, redis)

	zap.L().Sugar().Infof("[INFO] Notification gRPC server is running on %s", s.addr)
	return grpcServer.Serve(lis)
}