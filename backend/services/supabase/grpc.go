package main

import (
	"log"
	"net"

	handler "github.com/HappyNaCl/tpa-web/backend/services/supabase/handler/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/supabase/service"
	"google.golang.org/grpc"
)

type SupabaseGrpcHandler struct {
	addr string
}

func NewSupabaseGrpcHandler(addr string) *SupabaseGrpcHandler {
	return &SupabaseGrpcHandler{
		addr: addr,
	}
}

func (s *SupabaseGrpcHandler) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("[ERROR] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	supabaseService := service.NewSupabaseService()
	handler.NewSupabaseGrpcHandler(grpcServer, supabaseService)

	log.Println("[INFO] Supabase gRPC server is running on ", s.addr)
	return grpcServer.Serve(lis)
}