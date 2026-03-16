package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/users/database"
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
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	err = logger.Sync()

	db, err := config.ConnectDatabase("USER_DATABASE_URL")
	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to database: %v", err)
	}

	redis, err := config.ConnectRedis()
	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to redis: %v", err)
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

	sc, err := NewGRPCClient(os.Getenv("SUPABASE_SERVICE_URL"))
	if err != nil {
		panic(err)
	}

	defer sc.Close()

	grpcServer := NewUserGRPCServer(fmt.Sprintf(":%s", os.Getenv("USER_SERVICE_PORT")))
	grpcServer.Run(db, redis, sc)
}