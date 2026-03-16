package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/database"
	"go.uber.org/zap"
)

func main() {
	logger.Sync()

	redis, err := config.ConnectRedis()	
	if err != nil {
		zap.L().Fatal("Error connecting to Redis", zap.Error(err))
	}
	defer redis.Close()


	if err != nil {
		zap.L().Fatal("Error connecting to database", zap.Error(err))
		panic(err)
	}

	db, err := config.ConnectDatabase("INTERACTION_DATABASE_URL")
	if err != nil {
		zap.L().Fatal("Error connecting to database", zap.Error(err))
		panic(err)
	}

	rabbitConn, rabbitCh, err := config.ConnectPublisher("thread_liked", false)
	if err != nil {
		zap.L().Fatal("Error connecting to RabbitMQ", zap.Error(err))
		panic(err)
	}

	defer rabbitConn.Close()
	defer rabbitCh.Close()

	migrate := flag.Bool("migrate", false, "Run migrations")

	flag.Parse()

	if migrate != nil && *migrate {
		err := database.Migrate(db)
		if err != nil {
			log.Printf("Error migrating database: %v", err.Error())
			panic(err)
		}
	}

	grpcServer := NewInteractionGrpcHandler(fmt.Sprintf(":%s", os.Getenv("INTERACTION_SERVICE_PORT")))
	grpcServer.Run(db, redis, rabbitCh)
}