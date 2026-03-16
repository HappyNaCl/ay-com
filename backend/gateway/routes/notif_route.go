package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type NotificationRoute struct {
	handler *handler.NotificationHandler
}

// RegisterAdminRoute implements types.Routes.
func (r *NotificationRoute) RegisterAdminRoute(g *gin.RouterGroup) {
	panic("unimplemented")
}

func NewNotificationRoute(uc, nc *grpc.ClientConn) types.Routes {
	return &NotificationRoute{
		handler: handler.NewNotificationHandler(nc, uc),
	}
}

func (r *NotificationRoute) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/notification/:userId", r.handler.GetUserNotifications)
	v1.GET("/notification/user/preference", r.handler.GetNotificationPreference)
	v1.PUT("/notification/user/preference", r.handler.SetNotificationPreference)
}
