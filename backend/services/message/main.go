package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/message/database"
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
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	logger.Sync()

	db, err := config.ConnectDatabase("MESSAGE_DATABASE_URL")
	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to database: %v", err)
	}

	redis, err := config.ConnectRedis()
	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to redis: %v", err)
	}

	sc, err := NewGRPCClient(os.Getenv("SUPABASE_SERVICE_URL"))
	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to supabase service: %v", err)
	}

	migrate := flag.Bool("migrate", false, "Run migrations")
	flag.Parse()

	if migrate != nil && *migrate {
		err := database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
	}

	grpcServer := NewMessageGrpcServer(fmt.Sprintf(":%s", os.Getenv("MESSAGE_SERVICE_PORT")))
	grpcServer.Run(db, redis, sc)

}