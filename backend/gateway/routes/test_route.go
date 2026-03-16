package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type TestRoutes struct {
	handler *handler.TestHandler
}

// RegisterAdminRoute implements types.Routes.
func (r *TestRoutes) RegisterAdminRoute(g *gin.RouterGroup) {
	panic("unimplemented")
}

func NewTestRoutes(conn *grpc.ClientConn) types.Routes {
	return &TestRoutes{
		handler: handler.NewTestHandler(conn),
	}
}

func (r *TestRoutes) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.POST("/upload", r.handler.UploadImage)
}
