package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/database"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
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

	redis, err := config.ConnectRedis();
	if err != nil {
		panic(err)
	}

	defer redis.Close()

	uc, err := NewGRPCClient(os.Getenv("USER_SERVICE_URL"))
	if err != nil {
		panic(err)
	}

	defer uc.Close()

	sc, err := NewGRPCClient(os.Getenv("SUPABASE_SERVICE_URL"))
	if err != nil {
		panic(err)
	}

	defer sc.Close()

	db, err := config.ConnectDatabase("AUTH_DATABASE_URL")
	if err != nil {
		zap.L().Sugar().Fatalf("[ERROR] Failed to connect to database: %v", err)
		panic(err)
	}


	rabbitConn, rabbitCh, err := connectExchange("user_registration_exchange")

	if err != nil {
		panic(err)
	}

	defer rabbitConn.Close()

	defer rabbitCh.Close()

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

	redis.FlushAll(context.Background())

	grpc := NewAuthGrpcServer(fmt.Sprintf(":%s", os.Getenv("AUTH_SERVICE_PORT")))
	if err := grpc.Run(db, redis, uc, sc, rabbitCh); err != nil {
		zap.L().Sugar().Infof("[ERROR] Failed to run gRPC server: %v", err)
	}
}

func connectExchange(exchangeName string) (*amqp.Connection, *amqp.Channel, error) {
	url := os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil,  err
	}

	zap.L().Sugar().Infof("Connected to RabbitMQ: %s", url)

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil,  err
	}

	err = ch.ExchangeDeclare(
		exchangeName,
		"fanout",
		true, 
		false, 
		false, 
		false, 
		nil,   
	)

	if err != nil {
		ch.Close()
		conn.Close()
		zap.L().Sugar().Errorf("Failed to declare exchange %s: %s", exchangeName, err)
		return nil, nil, err
	}

	return conn, ch, nil
}