package sse

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
)

type NotificationSSE struct {
	clients map[string]*types.Client
	mu 	sync.Mutex
}

func NewNotificationSSE() *NotificationSSE {
	return &NotificationSSE{
		clients: make(map[string]*types.Client),
	}
}

func (s *NotificationSSE) Handler(c *gin.Context) {
	clientID := c.DefaultQuery("id", "")
	if clientID == "" || clientID == "null"  {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Client ID is required"})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Flush()

	client := &types.Client{
		Id:   clientID,
		Conn: make(chan string),
	}

	s.mu.Lock()
	s.clients[clientID] = client
	s.mu.Unlock()

	log.Printf("Client %s connected to notification SSE", clientID)
	go func() {
		for {
			msg := <-client.Conn
			c.SSEvent("message", msg)
			c.Writer.Flush()
		}
	}()

	<-c.Request.Context().Done()

	s.mu.Lock()
	delete(s.clients, clientID)
	s.mu.Unlock()

	log.Printf("Client %s disconnected", clientID)
}

func (s *NotificationSSE) SendNotification(clientID string, message types.ThreadEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()

	client, exists := s.clients[clientID]
	if !exists {
		return
	}

	jsonMessage, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}
	messageStr := string(jsonMessage)

	client.Conn <- messageStr
}