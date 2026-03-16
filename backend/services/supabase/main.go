package main

import (
	"fmt"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/logger"
	"github.com/joho/godotenv"
)

func main(){
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
	
	err = logger.Sync()

	grpcServer := NewSupabaseGrpcHandler(fmt.Sprintf(":%s", os.Getenv("SUPABASE_SERVICE_PORT")))
	grpcServer.Run()
}