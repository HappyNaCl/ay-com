package routes

import (
	handler "github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type MessageRoute struct {
	handler *handler.MessageHandler
}

// RegisterAdminRoute implements types.Routes.
func (r *MessageRoute) RegisterAdminRoute(g *gin.RouterGroup) {
	panic("unimplemented")
}

func NewMessageRoute(mc, uc *grpc.ClientConn) types.Routes {
	return &MessageRoute{
		handler: handler.NewMessageHandler(mc, uc),
	}
}

func (r *MessageRoute) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.POST("/chatroom", r.handler.CreateChatroom)
	v1.GET("/chatroom", r.handler.GetChatroomsByUser)
	v1.GET("/chatroom/:chatroomId", r.handler.GetChatByChatroom)

	v1.GET("/message/search", r.handler.SearchChatroom)

	v1.DELETE("/history/:chatroomId", r.handler.DeleteChatHistory)
}
