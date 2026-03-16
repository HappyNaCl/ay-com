package websocket

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/message"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type Message struct {
	Id				string `json:"id"`
	Type   			string `json:"type"`
	RoomID 		 	string `json:"roomId"`
	Username  		string `json:"username"`
	Content			string `json:"content"`
	CreatedAt	    int64  `json:"createdAt"`
}

type Hub struct {
	MessageService message.MessageServiceClient
	Rooms      map[string]map[*websocket.Conn]bool
	ConnRooms  map[*websocket.Conn]map[string]bool
	Broadcast  chan Message
	Mu         sync.RWMutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func NewHub(sc *grpc.ClientConn) *Hub {
	return &Hub{
		MessageService: message.NewMessageServiceClient(sc),
		Rooms:      make(map[string]map[*websocket.Conn]bool),
		ConnRooms:  make(map[*websocket.Conn]map[string]bool),
		Broadcast:  make(chan Message),
	}
}

func (h *Hub) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	username := c.Query("username")
	roomIDs := h.fetchUserRooms(username)
	zap.L()	.Sugar().Infof("User %s joined rooms: %v", username, roomIDs)
	for _, roomID := range roomIDs {
		h.addToRoom(roomID, conn)
		fmt.Printf("User %s joined room %s\n", username, roomID)
	}

	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			fmt.Println("Read error:", err)
			h.removeFromAllRooms(conn)
			break
		}

		if msg.Type == "chat" {
			h.Broadcast <- msg
		}
	}
}

func (h *Hub) fetchUserRooms(username string) []string {
	var results []string

	chatrooms, err := h.MessageService.GetChatroomByUser(context.Background(), &message.GetChatroomByUserRequest{
		Username: username,
	})

	if err != nil {
		fmt.Println("Error fetching chatrooms:", err)
		return nil
	}

	for _, r := range chatrooms.Chatrooms {
		results = append(results, r.Id)
	}
	return results
}

func (h *Hub) HandleMessages() {
	for {
		msg := <-h.Broadcast
		zap.L().Sugar().Infof("Broadcasting message: %v", msg)
		h.Mu.RLock()
		conns := h.Rooms[msg.RoomID]
		h.Mu.RUnlock()

		zap.L().Sugar().Infof("Sending message to %s: %v", msg.RoomID, len(conns))

		chatId, err := h.MessageService.CreateChat(context.Background(), &message.CreateChatRequest{
			Chat: &message.Chat{
				ChatroomId: msg.RoomID,
				Username:   msg.Username,
				Content:    msg.Content,
				CreatedAt:  msg.CreatedAt,
			},
		})

		if err != nil {
			zap.L().Sugar().Errorf("Error creating chat: %v", err)
			continue
		}

		msg.Id = chatId.String()

		for conn := range conns {
			err := conn.WriteJSON(msg)

			if err != nil {
				fmt.Println("Write error:", err)
				conn.Close()
				h.removeFromAllRooms(conn)
			}
		}
	}
}

func (h *Hub) addToRoom(roomID string, conn *websocket.Conn) {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	if _, exists := h.Rooms[roomID]; !exists {
		h.Rooms[roomID] = make(map[*websocket.Conn]bool)
	}
	h.Rooms[roomID][conn] = true

	if _, exists := h.ConnRooms[conn]; !exists {
		h.ConnRooms[conn] = make(map[string]bool)
	}
	h.ConnRooms[conn][roomID] = true
}

func (h *Hub) removeFromAllRooms(conn *websocket.Conn) {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	if roomMap, ok := h.ConnRooms[conn]; ok {
		for roomID := range roomMap {
			if conns, exists := h.Rooms[roomID]; exists {
				delete(conns, conn)
				if len(conns) == 0 {
					delete(h.Rooms, roomID)
				}
			}
		}
		delete(h.ConnRooms, conn)
	}
}
