package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/middleware"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type UserRoutes struct {
	handler *handler.UserHandler
}

func NewUserRoutes(uconn *grpc.ClientConn, aconn *grpc.ClientConn) *UserRoutes {
	return &UserRoutes{
		handler: handler.NewUserHandler(uconn, aconn),	
	}
}

func (r *UserRoutes) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.Use(middleware.AuthMiddleware())
	v1.GET("/user/mini-profile", r.handler.GetMiniProfile)
	v1.GET("/profile/:id", r.handler.GetProfile)
	v1.PUT("/profile/:id", r.handler.UpdateUser)
	v1.GET("/user/top-followed", r.handler.GetTopFollowedUser)
	v1.GET("/profile/search", r.handler.SearchUserProfile)
	v1.POST("/user/:id/follow", r.handler.FollowUser)
	v1.DELETE("/user/:id/follow", r.handler.UnfollowUser)

	v1.GET("/user/private", r.handler.GetUserPrivate)
	v1.PUT("/user/private", r.handler.UpdateUserPrivate)
}