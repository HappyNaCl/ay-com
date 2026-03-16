package types

import "github.com/gin-gonic/gin"

type Routes interface{
	RegisterRoutes(g *gin.RouterGroup)
	RegisterAdminRoute(g *gin.RouterGroup)
}

type Client struct {
	Id string
	Conn chan string
}

type ThreadEvent struct {
	Username string `json:"username"`
	Type 	 string `json:"type"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}