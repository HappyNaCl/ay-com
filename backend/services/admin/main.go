package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/admin/database"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewGRPCClient(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	zap.L().Sugar().Infof("gRPC client is connected to %s", addr)
	return conn, nil
}

func main() {
	godotenv.Load()

	logger.Sync()

	db, err := config.ConnectDatabase("ADMIN_DATABASE_URL")
	if err != nil {
		zap.L().Sugar().Fatalf("[ERROR] Failed to connect to database: %v", err)
		panic(err)
	}

	rabbitConn, rabbitCh, err := config.ConnectPublisher("admin:premium_request_approval", false)
	if err != nil {
		panic(err)
	}

	defer rabbitConn.Close()

	defer rabbitCh.Close()

	rabbitCh.QueueDeclare(
		"user_reports",
		true,  // durable
		false,  // delete when unused
		false,  // exclusive
		false,  // no-wait
		nil,    // arguments
	)

	fresh := flag.Bool("fresh", false, "Run fresh migrations and seed")

	flag.Parse()

	if fresh != nil && *fresh {
		err = database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
	}

	grpc := NewAdminGrpcServer(fmt.Sprintf(":%s", os.Getenv("ADMIN_SERVICE_PORT")))
	if err := grpc.Run(db, rabbitCh); err != nil {
		zap.L().Sugar().Infof("[ERROR] Failed to run gRPC server: %v", err)
	}
}