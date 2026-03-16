package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/middleware"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type AuthRoutes struct {
	handler *handler.AuthHandler
}

func NewAuthRoutes(conn *grpc.ClientConn) types.Routes {
	handler:= handler.NewAuthClient(conn)

	return &AuthRoutes{
		handler: handler,
	}
}

func (r *AuthRoutes) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.POST("/auth/register", r.handler.Register)
	v1.GET("/auth/question", r.handler.GetQuestion)
	v1.POST("/auth/otp", r.handler.CreateOTP)
	v1.POST("/auth/otp/verify", r.handler.VerifyOTP)
	v1.POST("/auth/recaptcha", r.handler.VerifyRecaptcha)
	v1.POST("/auth/login", r.handler.Login)
	v1.GET("/auth/refresh", r.handler.Refresh)
	v1.POST("/auth/user-question", r.handler.GetQuestionByEmail)
	v1.POST("/auth/email", r.handler.IsEmailExist)
	v1.POST("/auth/answer", r.handler.VerifyAnswer)
	v1.POST("/auth/password/reset", r.handler.ChangePassword)

	v1.Use(middleware.AuthMiddleware())
	v1.GET("/auth/me", r.handler.CheckMe)
	v1.POST("/auth/logout", r.handler.Logout)
	v1.POST("/auth/deactivate", r.handler.DeactivateAccount)
}

func (a *AuthRoutes) RegisterAdminRoute(v1 *gin.RouterGroup) {
	v1.POST("/auth/ban", a.handler.BanUser)
	v1.POST("/auth/unban", a.handler.UnbanUser)
	v1.GET("/auth/credentials", a.handler.GetAllCredential)
}