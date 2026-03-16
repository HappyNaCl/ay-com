package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type CommunityRoute struct {
	handler *handler.CommunityHandler
}

func (c *CommunityRoute) RegisterAdminRoute(v1 *gin.RouterGroup) {
	v1.POST("/community/category", c.handler.CreateCommunityCategory)
	v1.PUT("/community/category/:id", c.handler.UpdateCommunityCategory)
	v1.DELETE("/community/category/:id", c.handler.DeleteCommunityCategory)
}

func (c *CommunityRoute) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/community/category", c.handler.GetCommunityCategories)
	v1.GET("/community", c.handler.GetCommunities)

	v1.GET("/community/:id", c.handler.GetCommunityById)
}

func NewCommunityRoutes(ss, cs *grpc.ClientConn) types.Routes {
	return &CommunityRoute{
		handler: handler.NewCommunityHandler(ss, cs),
	}
}
