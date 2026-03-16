package sse

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)



type TimelineSSE struct {
	clients map[string]*types.Client
	mu sync.Mutex 
}

func NewTimelineSSE() *TimelineSSE {
	return &TimelineSSE{
		clients: make(map[string]*types.Client),
	}
}

func (s *TimelineSSE) Handler(c *gin.Context) {
	clientID := c.DefaultQuery("id", "")
	if clientID == "" || clientID == "null" {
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

	log.Printf("Client %s connected to Timeline SSE", clientID)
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
}

func (s *TimelineSSE) UpdateGlobal(message interface{}){
	jsonMessage, err := json.Marshal(message)
	if err != nil {
		zap.L().Error("Failed to marshal message", zap.Error(err))
		return
	}

	messageStr := string(jsonMessage)

	s.mu.Lock()

	for _, client := range s.clients {
		client.Conn <- messageStr
	}

	s.mu.Unlock()
}
