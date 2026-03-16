package main

import (
	"fmt"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/gateway/middleware"
	"github.com/HappyNaCl/tpa-web/backend/gateway/routes"
	"github.com/HappyNaCl/tpa-web/backend/gateway/sse"
	"github.com/HappyNaCl/tpa-web/backend/gateway/websocket"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config"
	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	docs "github.com/HappyNaCl/tpa-web/backend/gateway/docs"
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

	
	timelineSSE := sse.NewTimelineSSE()
	notifSSE := sse.NewNotificationSSE()

	authAddr := os.Getenv("AUTH_SERVICE_URL")
	authConn, err := NewGRPCClient(authAddr)
	if err != nil {
		panic(err)
	}

	supabaseAddr := os.Getenv("SUPABASE_SERVICE_URL")
	supabaseConn, err := NewGRPCClient(supabaseAddr)
	if err != nil {
		panic(err)
	}

	userAddr := os.Getenv("USER_SERVICE_URL")
	userConn, err := NewGRPCClient(userAddr)
	if err != nil {
		panic(err)
	}

	threadAddr := os.Getenv("THREAD_SERVICE_URL")
	threadConn, err := NewGRPCClient(threadAddr)
	if err != nil {
		panic(err)
	}

	interactionAddr := os.Getenv("INTERACTION_SERVICE_URL")
	interactionConn, err := NewGRPCClient(interactionAddr)
	if err != nil {
		panic(err)
	}

	notifAddr := os.Getenv("NOTIFICATION_SERVICE_URL")
	notifConn, err := NewGRPCClient(notifAddr)
	if err != nil {
		panic(err)
	}

	messageAddr := os.Getenv("MESSAGE_SERVICE_URL")
	messageConn, err := NewGRPCClient(messageAddr)
	if err != nil {
		panic(err)
	}

	adminAddr := os.Getenv("ADMIN_SERVICE_URL")
	adminConn, err := NewGRPCClient(adminAddr)
	if err != nil {
		panic(err)
	}

	communityAddr := os.Getenv("COMMUNITY_SERVICE_URL")
	communityConn, err := NewGRPCClient(communityAddr)
	if err != nil {
		panic(err)
	}
	zap.L().Sugar().Infof("%s", communityAddr)
	
	redis, err := config.ConnectRedis()
	if err != nil {
		zap.L().Sugar().Fatalf("Failed to connect to redis: %v", err)
		panic(err)
	}

	defer redis.Close()
	
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:   []string{"http://localhost:5173", "http://frontend:5173"},
		AllowCredentials: true,
		AllowMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:   []string{"Origin", "Content-Type", "Authorization", "Accept"},
	}))

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to the API Gateway",
		})
	})

	docs.SwaggerInfo.Title = "TPA Web API Gateway"
	docs.SwaggerInfo.Description = "API Gateway for TPA Web"
	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	v1 := r.Group("/api/v1")
	adminV1 := r.Group("/api/v1")
	adminV1.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())

	authRoutes := routes.NewAuthRoutes(authConn)
	authRoutes.RegisterRoutes(v1)
	authRoutes.RegisterAdminRoute(adminV1)

	userRoutes := routes.NewUserRoutes(userConn, authConn)
	userRoutes.RegisterRoutes(v1)

	threadRoutes := routes.NewThreadRoute(threadConn, userConn, interactionConn, redis, timelineSSE, notifSSE)
	threadRoutes.RegisterRoutes(v1)
	threadRoutes.RegisterAdminRoute(adminV1)

	notifRoutes := routes.NewNotificationRoute(userConn, notifConn)
	notifRoutes.RegisterRoutes(v1)

	messageRoutes := routes.NewMessageRoute(messageConn, userConn)
	messageRoutes.RegisterRoutes(v1)

	adminRoutes := routes.NewAdminRoute(adminConn, supabaseConn, userConn, authConn, communityConn)
	adminRoutes.RegisterAdminRoute(adminV1)
	adminRoutes.RegisterRoutes(v1)

	communityRoutes := routes.NewCommunityRoutes(supabaseConn, communityConn)
	communityRoutes.RegisterAdminRoute(adminV1)
	communityRoutes.RegisterRoutes(v1)


	test := r.Group("/test")
	testRoutes := routes.NewTestRoutes(supabaseConn)
	testRoutes.RegisterRoutes(test)

	sseRoute := r.Group("/sse")

	sseRoute.GET("/timeline", middleware.SSEMiddleware(), timelineSSE.Handler)
	sseRoute.GET("/notification", middleware.SSEMiddleware(), notifSSE.Handler)

	wsRoute := r.Group("/ws")

	hub := websocket.NewHub(messageConn)
	go hub.HandleMessages()
	wsRoute.GET("/chatroom", hub.HandleWebSocket)

	
	addr := fmt.Sprintf(":%s", os.Getenv("API_GATEWAY_PORT"))
	zap.L().Sugar().Infof("API Gateway is running on %s", addr)
	r.Run(addr)

	defer authConn.Close()
	defer supabaseConn.Close()
	defer userConn.Close()
	defer threadConn.Close()
}