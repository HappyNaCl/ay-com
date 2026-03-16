package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type AdminRoute struct {
	handler *handler.AdminHandler
}

// RegisterAdminRoute implements types.Routes.
func (a *AdminRoute) RegisterAdminRoute(v1 *gin.RouterGroup) {
	v1.GET("/premium", a.handler.GetPremiumRequests)
	v1.POST("/premium", a.handler.CreatePremiumRequest)
	v1.GET("/check-premium", a.handler.HasRequestGoing)
	v1.POST("/premium/:requestId/approve", a.handler.ApprovePremiumRequest)
	v1.POST("/premium/:requestId/reject", a.handler.RejectPremiumRequest)

	v1.POST("/newsletter", a.handler.SendNewsletter)
	
	v1.POST("/report", a.handler.CreateUserReport)
	v1.GET("/report", a.handler.GetUserReports)
	v1.POST("/report/:reportId/approve", a.handler.ApproveUserReport)
	v1.POST("/report/:reportId/reject", a.handler.RejectUserReport)

	v1.POST("/community-request/:requestId/approve", a.handler.ApproveCommunityRequest)
	v1.POST("/community-request/:requestId/reject", a.handler.RejectCommunityRequest)
}

// RegisterRoutes implements types.Routes.
func (a *AdminRoute) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.POST("/community-request", a.handler.CreateCommunityRequest)
	v1.GET("/community-request", a.handler.GetCommunityRequests)
}

func NewAdminRoute(conn *grpc.ClientConn, sc, uc, ac, cc *grpc.ClientConn) types.Routes {
	return &AdminRoute{
		handler: handler.NewAdminHandler(conn, sc, uc, ac, cc),
	}
}
