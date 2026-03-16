package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/database"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/rabbitmq"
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
	logger.Sync()
	
	db, err := config.ConnectDatabase("NOTIFICATION_DATABASE_URL")
	if err != nil {
		log.Printf("Error connecting to database: %v", err.Error())
		panic(err)
	}

	redis, err := config.ConnectRedis()
	if err != nil {
		log.Printf("Error connecting to Redis: %v", err.Error())
		panic(err)
	}

	userConn, err := NewGRPCClient(os.Getenv("USER_SERVICE_URL"))
	if err != nil {
		zap.L().Sugar().Infof("Error connecting to user service: %v", err.Error())
		panic(err)
	}
	threadConn, err := NewGRPCClient(os.Getenv("THREAD_SERVICE_URL"))
	if err != nil {
		zap.L().Sugar().Infof("Error connecting to thread service: %v", err.Error())
		panic(err)
	}

	userClient := users.NewUserServiceClient(userConn)
	threadClient := thread.NewThreadServiceClient(threadConn)

	migrate := flag.Bool("migrate", false, "Run migrations")
	flag.Parse()

	if migrate != nil && *migrate {
		err := database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
	}

	grpcServer := NewNotificationGrpcHandler(fmt.Sprintf(":%s", os.Getenv("NOTIFICATION_SERVICE_PORT")))
	go grpcServer.Run(db, redis)

    err = rabbitmq.SetupConsumer(db, userClient, threadClient)
    if err != nil {
        log.Printf("Error setting up consumer: %v", err.Error())
        panic(err)
    }

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("Notification service started.")
	<-sigChan
	log.Println("Shutting down notification service...")
}