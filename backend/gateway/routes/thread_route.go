package routes

import (
	"github.com/HappyNaCl/tpa-web/backend/gateway/handler"
	"github.com/HappyNaCl/tpa-web/backend/gateway/sse"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type ThreadRoute struct {
	handler *handler.ThreadHandler
}

// RegisterAdminRoute implements types.Routes.
func (t *ThreadRoute) RegisterAdminRoute(v1 *gin.RouterGroup) {
	v1.POST("/thread/category", t.handler.CreateThreadCategory)
	v1.PUT("/thread/category/:categoryId", t.handler.UpdateThreadCategory)
	v1.DELETE("/thread/category/:categoryId", t.handler.DeleteThreadCategory)
}

func NewThreadRoute(threadConn, userConn, interConn *grpc.ClientConn, redis *redis.Client,
	timelineSSE *sse.TimelineSSE, notifSSE *sse.NotificationSSE) types.Routes {
	return &ThreadRoute{
		handler: handler.NewThreadHandler(threadConn, userConn, interConn, redis, timelineSSE, notifSSE),
	}
}

func (t ThreadRoute) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/thread/category", t.handler.GetThreadCategories)
	v1.POST("/thread", t.handler.CreateThread)
	v1.GET("/thread", t.handler.GetGlobalThreads)
	v1.GET("/thread/following", t.handler.GetFollowingThread)

	v1.GET("/thread/:threadId", t.handler.GetThreadDetails)
	v1.DELETE("/thread/:threadId", t.handler.DeleteThread)

	v1.GET("/thread/user/:userId", t.handler.GetUserThreads)
	v1.GET("/thread/liked-by/:userId", t.handler.GetUserLikedThreads)
	v1.GET("/thread/replied-by/:userId", t.handler.GetUserReplies)
	v1.GET("/thread/user-media/:userId", t.handler.GetUserMedia)

	v1.GET("/thread/tags/:tag", t.handler.GetTagRelatedThreads)
	v1.GET("/thread/search", t.handler.SearchRelatedThreads)
	v1.GET("/thread/search/media", t.handler.SearchRelatedMedia)

	v1.GET("/thread/bookmarks", t.handler.GetUserBookmarks)

	v1.POST("/thread/:threadId/like", t.handler.LikeThread)
	v1.DELETE("/thread/:threadId/like", t.handler.UnlikeThread)

	v1.POST("/thread/:threadId/bookmark", t.handler.BookmarkThread)
	v1.DELETE("/thread/:threadId/bookmark", t.handler.UnbookmarkThread)

	v1.POST("/thread/:threadId/repost", t.handler.RepostThread)
	v1.DELETE("/thread/:threadId/repost", t.handler.UnrepostThread)

	v1.GET("/tags/top", t.handler.GetTopTags)

	v1.POST("/thread/:threadId/pin", t.handler.PinThread)
	v1.DELETE("/thread/:threadId/pin", t.handler.UnpinThread)
}