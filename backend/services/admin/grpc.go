package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/admin/handler/admin"
	"github.com/HappyNaCl/tpa-web/backend/services/admin/service"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type AdminGrpcServer struct {
	addr string
}

func NewAdminGrpcServer(addr string) *AdminGrpcServer {
	return &AdminGrpcServer{
		addr: addr,
	}
}

func (s *AdminGrpcServer) Run(db *gorm.DB, rabbitCh *amqp.Channel) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()

	premiumService := service.NewPremiumRequestService(db, rabbitCh)
	reportService := service.NewUserReportService(db, rabbitCh)
	handler.NewAdminGrpcHandler(grpcServer, rabbitCh, premiumService, reportService)
	
	log.Println("[INFO] Auth gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}