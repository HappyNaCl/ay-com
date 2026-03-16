package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/community/database"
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

func main(){
	godotenv.Load()

	logger.Sync()

	db, err := config.ConnectDatabase("COMMUNITY_DATABASE_URL")
	if err != nil {
		zap.L().Sugar().Fatalf("[ERROR] Failed to connect to database: %v", err)
		panic(err)
	}

	
	migrate := flag.Bool("migrate", false, "Run migrations")
	seed := flag.Bool("seed", false, "Run seeders")
	fresh := flag.Bool("fresh", false, "Run fresh migrations and seed")

	flag.Parse()

	if migrate != nil && *migrate {
		err = database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
	}

	if seed != nil && *seed {
		err = database.Seed(db)
		if err != nil {
			log.Printf("Error seeding database: %v", err.Error())
			panic(err)
		}
	}

	if fresh != nil && *fresh {
		err = database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
		err = database.Seed(db)
		if err != nil {
			log.Printf("Error seeding database: %v", err.Error())
			panic(err)
		}
	}

	grpc := NewCommunityGrpcServer(fmt.Sprintf(":%s", os.Getenv("COMMUNITY_SERVICE_PORT")))
	if err := grpc.Run(db); err != nil {
		zap.L().Sugar().Infof("[ERROR] Failed to run gRPC server: %v", err)
	}
}